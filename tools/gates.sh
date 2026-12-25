#!/usr/bin/env bash
# The gates before a commit, one at a time, cut to what the branch changes against origin/master (`make gates`). A file
# that no rule below places runs every gate. CI runs every test in full on every push.
#
#   Go     the test packages that depend on a changed package, from `go list`, or that read a changed file; -short takes
#          a sample of the suites' three-block reruns (comparesResults in sim/core/test_suite.go)
#   vitest the test files that import a changed file, and those that read the tree from disk
#
# FULL=1 runs everything, BASE=<ref> compares with another ref, JOBS=<n> is how many cores the Go gates take.
#
# CI alone runs the checks of the SIML extension (tools/vscode-apl) and of the tree-sitter grammar, and builds the site
# with its wasm.
set -uo pipefail
if [ "${BASH_VERSINFO[0]}" -lt 4 ]; then
	echo "make gates needs bash 4 or newer; this one is $BASH_VERSION"
	exit 1
fi
cd "$(dirname "$0")/.." || exit 1

jobs=${JOBS:-4}
export GOMAXPROCS=$jobs
# Without it a build is cached under the checkout's path, so every worktree compiles the sim again.
export GOFLAGS="${GOFLAGS:-} -trimpath"
module=github.com/wowsims/forever
logs=$(mktemp -d)

# One run at a time on this machine, whatever the checkout: two together starve each other until tests time out.
if command -v flock > /dev/null; then
	exec 9> "/tmp/wowsims-gates-$(id -u).lock"
	flock -n 9 || { echo "Waiting for the gates of another checkout"; flock -w 1800 9; } ||
		{ echo "They still run after 30 minutes: fuser /tmp/wowsims-gates-$(id -u).lock names the process"; exit 1; }
fi

failed=()
run() { # run NAME COMMAND...
	local name=$1 log=$logs/${1//[^a-z]/-}.log start=$SECONDS
	shift
	if nice -n 10 "$@" > "$log" 2>&1 9>&-; then
		printf 'ok    %-28s %4ds\n' "$name" $((SECONDS - start))
	else
		printf 'FAIL  %-28s %4ds  %s\n' "$name" $((SECONDS - start)) "$log"
		grep -vE '^ok |no test files' "$log" | tail -40
		failed+=("$name")
	fi
}

# What changed: committed, staged, unstaged and untracked, a rename as both its names.
base=$(git merge-base HEAD "${BASE:-origin/master}") || exit 1
mapfile -t changed < <({ git diff --name-only --no-renames "$base"; git ls-files --others --exclude-standard; } | sort -u)
full=${FULL:-}
packages=() # Go packages that changed: the tests of every package that depends on one run.
readers=()  # Go packages whose own tests alone read a changed file.
ci_only=()  # Files only a check of CI reads.
ui= all_ui= spelldata=

go_package() { # The Go package a file belongs to: its folder, or the nearest one above that holds Go files.
	local dir=$1
	while dir=$(dirname "$dir") && [ "$dir" != . ]; do
		compgen -G "$dir/*.go" > /dev/null || continue
		case $1 in
			*_test.go | *.results | */testdata/*) readers+=("$dir") ;;
			*) packages+=("$dir") ;;
		esac
		return
	done
}

# The Go files the TypeScript constants are generated from, and the ones a UI test reads.
ui_go=" $(sed -n 's/^AUTO_GEN_FILES_TS_DEPS := //p' makefile) sim/core/stats/stats.go sim/encounters/dynamic_adds_ai.go "

for file in "${changed[@]}"; do
	[[ $ui_go == *" $file "* ]] && ui=1 all_ui=1
	case $file in *_auto_gen.*) readers+=(tools/database) spelldata=1 ;; esac
	case $file in
		*.md | docs/* | .github/* | .claude/* | skills-lock.json) ;;
		ui/specs/*/*.siml | ui/specs/*/*.json)
			class=${file#ui/specs/}
			readers+=($(git grep -lE "ui/specs(/${class%%/*}/|[^/])" -- '*_test.go' | xargs -r -n1 dirname | sort -u))
			ui=1
			# A .siml file also reads the files its use lines name, which vite does not list as imports.
			[[ $file == *.siml ]] && all_ui=1
			;;
		ui/sim/talents/*) readers+=(sim/siml/gen tools/database) ui=1 ;;
		ui/*.go | ui/worker/highs.wasm) go_package "$file" ;;
		ui/styles/*) ui=1 all_ui=1 ;; # Tests read these as text, past the import graph.
		ui/*) ui=1 ;;
		proto/*) packages+=(sim/core/proto) readers+=(tools/database/buffmanifest) ui=1 all_ui=1 ;;
		assets/database/*) packages+=(assets/database) readers+=(tools/database) ui=1 all_ui=1 ;;
		assets/db_inputs/*) readers+=(tools/database) spelldata=1 ;;
		assets/* | schemas/* | .storybook/* | .oxlintrc.json | workers/* | tools/vite/*) ui=1 all_ui=1 ;;
		sim/siml/*) go_package "$file"; ui=1 all_ui=1 ;;
		tools/database/*) go_package "$file"; spelldata=1 ;;
		tools/vscode-* | tools/tree-sitter-siml/* | tools/zed-siml/* | .vscode/*) ci_only+=("$file") ;;
		sim/* | cmd/* | tools/*/*) go_package "$file" ;;
		*) full=1 ;;
	esac
done

# The test packages of the patterns that a change reaches, under the given build tags.
affected() { # affected TAGS PATTERN...
	local tags=$1
	shift
	if [ -n "$full" ]; then
		go list -tags="$tags" "$@"
		return
	fi
	go list -tags="$tags" -test -f '{{.ImportPath}} {{join .Deps " "}}' "$@" |
		awk -v packages="${packages[*]}" -v readers="${readers[*]}" -v module="$module/" '
			BEGIN {
				n = split(packages, names, " "); for (i = 1; i <= n; i++) changed[module names[i]]
				n = split(readers, names, " "); for (i = 1; i <= n; i++) reads[module names[i]]
			}
			$1 ~ /\.test$/ {
				package = substr($1, 1, length($1) - 5)
				hit = package in changed || package in reads
				for (i = 2; i <= NF && !hit; i++) hit = $i in changed
				if (hit) print package
			}'
}
go_tests() { # go_tests NAME TAGS PATTERN...
	local name=$1 tags=$2 short=-short tests
	shift 2
	[ -n "$full" ] && short=
	if ! tests=$(affected "$tags" "$@"); then
		echo "FAIL  $name: go list cannot read the packages"
		failed+=("$name")
	elif [ -n "$tests" ]; then
		run "$name ($(wc -l <<< "$tests"))" env GOARCH=amd64 go test -p "$jobs" $short -vet=off -ldflags='-s -w' -tags="$tags" $tests
	fi
}

if [ -n "$full" ] || [ $((${#packages[@]} + ${#readers[@]})) -gt 0 ]; then
	run 'go sources' make sim/core/proto/api.pb.go binary_dist/dist.go
	run 'go vet' go vet -tags=with_db ./sim/... ./cmd/... ./tools/...
	go_tests 'go test' with_db ./sim/... ./cmd/... ./tools/spelldata/...
	go_tests 'go test, no database' '' ./sim/siml/... ./tools/database/... ./tools/gen_buffs_proto/... ./tools/tooltip/...
	# It compares the protos with origin/master through buf, which the test cache does not see.
	if [ -n "$full" ] || [[ " ${packages[*]} " == *" sim/core/proto "* ]]; then
		run 'proto versioning' go test -count=1 -tags=with_db -run '^TestProtoVersioning$' ./sim/core/
	fi
	[ -n "$full$spelldata" ] && [ -s tools/database/wowsims.db ] && run 'spelldata-check' make spelldata-check
fi

# Everything the UI gates can read: the tree without the Go sim, but for the files of it named above, and what is generated.
ui_inputs() {
	node -v
	{
		git ls-files --cached --others --exclude-standard -- . ':!sim' ':!cmd' ':!docs' ':!.github' ':!*.md'
		git ls-files --cached --others --exclude-standard -- sim/siml $ui_go
		find ui/generated -type f
	} | sort -u | tr '\n' '\0' | xargs -0 sha1sum 2>&1
}
green=node_modules/.cache/gates-ui.green # The hash of ui_inputs at the last green run here, as go test caches a pass.

if [ -n "$full$ui" ]; then
	run 'ui sources' make ui/generated/proto/api.ts go-to-ts bin/wowsimcli
	inputs="$(ui_inputs | sha1sum) $([ -n "$full$all_ui" ] && echo all)"
	if [ -z "$full" ] && [ "$inputs" = "$(cat "$green" 2> /dev/null)" ]; then
		echo "ok    ui gates                      (cached)"
	else
		reds=${#failed[@]}
		# For the first check of a checkout, which has no .tsbuildinfo yet: 1.8 GB instead of 2.5.
		run 'type-check' env GOGC=25 npm run type-check -- --checkers 2
		run 'lint' npm run lint
		run 'locales' npm run test:locales
		if [ -n "$full$all_ui" ]; then
			run 'vitest' npm run test:unit
		else
			mapfile -t files < <(
				printf '%s\n' "${changed[@]}" | grep -E '^ui/.*\.(ts|tsx|css|json)$' | while read -r file; do [ -e "$file" ] && echo "$file"; done
				git grep -lE "node:fs|/testing/tailwind/" -- 'ui/*.test.ts' 'ui/*.test.tsx'
			)
			run 'vitest, affected' npx vitest related --run "${files[@]}"
		fi
		run 'storybook' env NODE_OPTIONS=--max-old-space-size=1024 npm run storybook:build
		[ ${#failed[@]} -eq "$reds" ] && echo "$inputs" > "$green"
	fi
fi

run 'format' npm run fmt
run 'skills' make skills-check

if [ ${#failed[@]} -gt 0 ]; then
	echo "RED: ${failed[*]}"
	exit 1
fi
rm -rf "$logs"
[ ${#ci_only[@]} -gt 0 ] && echo "Checked by CI alone: ${ci_only[*]}"
echo "GREEN${full:+, every gate in full}"
