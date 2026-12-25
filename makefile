# A partially written target (e.g. the two-step wasm gzip recipe killed mid-write) must
# not be treated as up to date on the next run.
.DELETE_ON_ERROR:

OUT_DIR := dist/forever
# Windows won't launch an extensionless binary -- air just pops a file-association prompt.
BIN_EXT := $(shell go env GOEXE)
# assets/icons is gitignored and copied whole by the .dirstamp recipe below.
ASSETS_INPUT := $(shell find assets/ -type f -not -path 'assets/icons/*')
ASSETS := $(patsubst assets/%,$(OUT_DIR)/assets/%,$(ASSETS_INPUT))
# Recursive wildcard function. Needs to be '=' instead of ':=' because of recursion.
rwildcard = $(foreach d,$(wildcard $(1:=/*)),$(call rwildcard,$d,$2) $(filter $(subst *,%,$2),$d))
GOROOT := $(shell go env GOROOT)
UI_SRC := $(shell find ui -name '*.ts' -o -name '*.tsx' -o -name '*.css' -o -name '*.html' -o -name '*.json' -o -name '*.siml')
# The bundle names the commit it is built from and the last changes to each spec (tools/vite/build_info.mts),
# so a commit or checkout rebuilds it: index changes on every commit and checkout, HEAD on a branch switch,
# and --git-dir names a worktree's own folder.
GIT_DIR := $(shell git rev-parse --git-dir 2>/dev/null)
AUTO_GEN_FILES_TS := ui/sim/player/classes/capabilities_auto_gen.ts ui/sim/bulk/constants_auto_gen.ts ui/sim/wasm/bulk_sim/constants_auto_gen.ts ui/sim/proto/sim_tables_auto_gen.ts ui/sim/wasm/rounds_constants_auto_gen.ts
AUTO_GEN_FILES_TS_DEPS := sim/core/base_stats.go sim/core/constants.go sim/core/target.go sim/core/target_ai.go sim/core/expected_stat_mods_auto_gen.go sim/encounters/register_all.go sim/encounters/onyxia_ai.go sim/core/versus.go sim/core/bulk/candidates.go sim/core/bulk/ranking.go sim/core/bulk/bulk_sim.go sim/core/consumes_imbues.go sim/core/database.go sim/core/itemfit/itemfit.go sim/core/rounds/rule.go tools/database/gen_character_constants_ts.go tools/database/gen_bulksim_constants.ts.go tools/database/gen_sim_tables_ts.go tools/database/gen_rounds_constants_ts.go sim/core/proto/api.pb.go

# The icons `make icons` decoded, if any, are copied whole when this recipe runs; a newer manifest.json from a
# later `make icons` reruns it.
$(OUT_DIR)/.dirstamp: \
  $(OUT_DIR)/lib.wasm.gz \
  $(OUT_DIR)/siml_names.json \
  ui/generated/proto/api.ts \
  $(ASSETS) \
  $(wildcard assets/icons/manifest.json) \
  $(OUT_DIR)/bundle/.dirstamp
	rm -rf $(OUT_DIR)/assets/icons
	if [ -d assets/icons ]; then cp -r assets/icons $(OUT_DIR)/assets/; fi
	touch $@

$(OUT_DIR)/bundle/.dirstamp: \
  $(UI_SRC) \
  $(AUTO_GEN_FILES_TS) \
  vite.config.mts \
  vite.build-workers.mts \
  tools/vite/spec_pages.mts \
  tools/vite/siml.mts \
  tools/vite/build_info.mts \
  assets/db_inputs/spell_store_inputs.json \
  $(if $(GIT_DIR),$(GIT_DIR)/HEAD $(GIT_DIR)/index) \
  node_modules \
  tsconfig.json \
  ui/generated/proto/api.ts \
  sim/siml/names.json \
  sim/siml/forms.json \
  $(filter-out %_test.go,$(wildcard sim/siml/*.go)) \
  $(if $(WOWSIMCLI),,| bin/wowsimcli$(BIN_EXT))
	node_modules/typescript/bin/tsc --noEmit
	node vite.build-workers.mts
	npx vite build
	touch $@

.PHONY: clean
clean:
	rm -rf ui/generated/proto/*.ts \
	  sim/core/proto/*.pb.go \
	  wowsimforever$(BIN_EXT) \
	  .goreleaser-dist \
	  dist \
	  bin/wowsimcli$(BIN_EXT) \
	  binary_dist \
	  ui/generated/proto/*.ts \
	  node_modules
	find . -name "*.results.tmp" -type f -delete

ui/generated/proto/api.ts: proto/*.proto node_modules
	mkdir -p ui/generated/proto
	npx protoc --ts_opt generate_dependencies --ts_out ui/generated/proto --proto_path proto proto/api.proto
	npx protoc --ts_out ui/generated/proto --proto_path proto proto/test.proto
	npx protoc --ts_out ui/generated/proto --proto_path proto proto/ui.proto

# The SIML name table, generated from what the sim registers and the database. The build reads the committed table;
# make siml-names regenerates it. The generator keeps every name the committed table holds and adds the new ones, so
# commit the table with the change that adds them.
.PHONY: siml-names
siml-names: sim/core/proto/api.pb.go
	go run --tags=with_db ./sim/siml/cmd/simlnames -w

.PHONY: package.json

package.json:
# Checks if the system is FreeBSD and jq is installed. This is due to the need to switch out the vite package for rollup on FreeBSD.
ifeq ($(shell uname -s), FreeBSD)
	@if ! command -v jq > /dev/null; then \
		echo "jq is not installed. Please install jq to proceed."; \
		exit 1; \
	fi; \
	\
	echo "Checking and updating package.json for FreeBSD..."; \
	\
	if ! grep -q '"overrides"' package.json; then \
		jq '. + { "overrides": { "vite": { "rollup": "npm:@rollup/wasm-node@4.13.0" } } }' package.json > package.json.tmp && mv package.json.tmp package.json && npm install; \
	else \
		jq '.overrides += { "vite": { "rollup": "npm:@rollup/wasm-node@4.13.0" } }' package.json > package.json.tmp && mv package.json.tmp package.json && npm install; \
	fi
endif

package-lock.json:
	npm install

node_modules: package-lock.json
	npm ci

# What tools/vite/siml.mts reads .siml imports with when $WOWSIMCLI is unset. It is built with the database and the name
# table, so every siml command runs on it too. It stays out of dist: the pull request preview uploads all of dist to
# Cloudflare Pages, which refuses a file over 25 MiB.
bin/wowsimcli$(BIN_EXT): sim/core/proto/api.pb.go sim/siml/forms.json sim/siml/llm_head.txt sim/siml/names.json assets/database/db.bin assets/database/leftover_db.bin $(filter-out %_test.go,$(call rwildcard,sim,*.go) $(call rwildcard,cmd/wowsimcli,*.go) $(call rwildcard,tools/spelldata,*.go))
	go build --tags=with_db -o $@ ./cmd/wowsimcli

# Run before committing, and after a change to proto/apl.proto: refresh the SIML name table and the wowsims-siml
# skill, then check the files under ui/specs read and are canonical. When the skill changes, npm run skills:install
# records its hash in skills-lock.json, which is committed with it.
.PHONY: siml
siml: siml-names
	go run ./cmd/wowsimcli siml llm -o .github/skills/wowsims-siml/SKILL.md
	go run --tags=with_db ./cmd/wowsimcli siml fmt -check ui/specs

# Generic rule for hosting any class directory
.PHONY: host_%
host_%: $(OUT_DIR) node_modules $(AUTO_GEN_FILES_TS)
	npx http-server $(OUT_DIR)/..

.PHONY: wasm
wasm: $(OUT_DIR)/lib.wasm.gz

# Builds the generic .wasm, with all items included.
# Published gzipped: Cloudflare Pages caps files at 25 MiB.
# The main thread decompresses and compiles it once (see getSharedWasmModule in
# ui/sim/workers/worker_pool.ts) and shares the compiled module with every worker.
WASM_FEATURES := --enable-sign-ext --enable-nontrapping-float-to-int --enable-mutable-globals --enable-bulk-memory
$(OUT_DIR)/lib.wasm.gz: sim/wasm/* sim/core/proto/api.pb.go sim/siml/forms.json $(filter-out sim/core/items/all_items.go, $(call rwildcard,sim,*.go))
	@echo "Starting webassembly compile now..."
	@if GOOS=js GOARCH=wasm go build -ldflags "-w -s" -o ./$(OUT_DIR)/lib.wasm ./sim/wasm/; then \
		printf "\033[1;32mWASM compile successful.\033[0m\n"; \
	else \
		printf "\033[1;31mWASM COMPILE FAILED\033[0m\n"; \
		exit 1; \
	fi
	@if command -v wasm-opt >/dev/null 2>&1; then \
		echo "Optimizing wasm with wasm-opt..."; \
		wasm-opt -O3 $(WASM_FEATURES) $(OUT_DIR)/lib.wasm -o $(OUT_DIR)/lib.wasm.tmp && mv -f $(OUT_DIR)/lib.wasm.tmp $(OUT_DIR)/lib.wasm; \
	else \
		printf "\033[1;33mwasm-opt not found -- skipping optimization (install binaryen to enable).\033[0m\n"; \
	fi
	gzip -9 -f -n $(OUT_DIR)/lib.wasm

# The SIML name table, which the site's workers and the web server read SIML with: lib.wasm and the server are built
# without the with_db tag, so neither holds one.
$(OUT_DIR)/siml_names.json: sim/siml/names.json
	mkdir -p $(@D)
	cp $< $@

$(OUT_DIR)/assets/%: assets/%
	mkdir -p $(@D)
	cp $< $@
	rm -rf $(OUT_DIR)/assets/db_inputs


binary_dist/dist.go: sim/web/dist.go.tmpl
	mkdir -p binary_dist/forever
	touch binary_dist/forever/embedded
	cp sim/web/dist.go.tmpl binary_dist/dist.go

binary_dist: $(OUT_DIR)/.dirstamp
	rm -rf binary_dist
	mkdir -p binary_dist
	cp -r $(OUT_DIR) binary_dist/
	rm -f binary_dist/forever/lib.wasm binary_dist/forever/lib.wasm.gz
	rm -rf binary_dist/forever/assets/db_inputs
	rm binary_dist/forever/assets/database/db.bin
	rm binary_dist/forever/assets/database/leftover_db.bin

# Rebuild the protobuf generated code.
.PHONY: proto
proto: sim/core/proto/api.pb.go ui/generated/proto/api.ts

# The buff messages come from the checked-in manifest, not from hand-edited proto. The manifest
# imports the compiled protos, so this is run by hand after a manifest edit rather than as a
# prerequisite of them; TestBuffFilesRegenerateFromTheCommittedInputs fails while buffs.proto is stale.
.PHONY: buffs-proto
buffs-proto:
	go run ./tools/gen_buffs_proto

# Builds the web server with the compiled client.
.PHONY: wowsimforever
wowsimforever: binary_dist devserver

.PHONY: devserver
devserver: sim/core/proto/api.pb.go sim/web/*.go binary_dist/dist.go sim/siml/names.json $(OUT_DIR)/siml_names.json
	@echo "Starting server compile now..."
	@if go build -o wowsimforever$(BIN_EXT) ./sim/web ; then \
		printf "\033[1;32mBuild Completed Successfully\033[0m\n"; \
	else \
		printf "\033[1;31mBUILD FAILED\033[0m\n"; \
		exit 1; \
	fi

.PHONY: air
air:
ifeq ($(WATCH), 1)
	@if ! command -v air; then \
		echo "Missing air dependency. Please run \`make setup\`"; \
		exit 1; \
	fi
endif

rundevserver: air devserver $(AUTO_GEN_FILES_TS)
ifeq ($(WATCH), 1)
	node vite.build-workers.mts & npx vite build -m development --watch &
	ulimit -n 10240 && air -tmp_dir "/tmp" -build.include_ext "go,proto" -build.args_bin "--usefs=true --launch=false" -build.bin "./wowsimforever$(BIN_EXT)" -build.cmd "make devserver" -build.exclude_dir "assets,dist,node_modules,ui,tools"
else
	./wowsimforever$(BIN_EXT) --usefs=true --launch=false --host=":3333"
endif

# A local dry run of the release: every archive and checksums.txt go into .goreleaser-dist, and nothing is published.
# release.yml publishes with the same .goreleaser.yaml on this goreleaser version; check-goreleaser accepts any installed one.
GORELEASER_VERSION := v2.20.3

.PHONY: check-goreleaser
check-goreleaser:
	@if ! command -v goreleaser > /dev/null; then \
		echo "Missing goreleaser. Install it with:"; \
		echo "  go install github.com/goreleaser/goreleaser/v2@$(GORELEASER_VERSION)"; \
		echo "and make sure $$(go env GOPATH)/bin is on your PATH."; \
		exit 1; \
	fi

.PHONY: release
release: check-goreleaser binary_dist binary_dist/dist.go
	goreleaser release --snapshot --clean
	rm -f ./sim/web/icon_windows_amd64.syso

sim/core/proto/api.pb.go: proto/*.proto
	@if go version -m "$$(command -v protoc-gen-go)" 2>/dev/null | grep -qE '^[[:space:]]+mod[[:space:]]+github\.com/golang/protobuf[[:space:]]'; then \
		echo "ERROR: your protoc-gen-go is the deprecated github.com/golang/protobuf plugin;"; \
		echo "it generates code that no longer builds against this repo's protobuf version."; \
		echo "Fix:  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest"; \
		echo "then: rm -f sim/core/proto/*.pb.go && retry"; \
		exit 1; \
	fi
# Distro protoc packages (e.g. Ubuntu/WSL's protobuf-compiler) bundle a
# descriptor.proto whose go_package still points at the deprecated
# github.com/golang/protobuf path, which is no longer a dependency. Pin the
# mapping so common.proto's MessageOptions extension resolves to descriptorpb.
	protoc -I=./proto \
		--go_opt=Mgoogle/protobuf/descriptor.proto=google.golang.org/protobuf/types/descriptorpb \
		--go_out=./sim/core ./proto/*.proto

$(AUTO_GEN_FILES_TS): $(AUTO_GEN_FILES_TS_DEPS)
	go run ./tools/database/gen_db -gen=go-to-ts

.PHONY: go-to-ts
go-to-ts: $(AUTO_GEN_FILES_TS)

.PHONY: character-constants-ts
character-constants-ts: go-to-ts

# Only useful for building the lib on a host platform that matches the target platform
.PHONY: locallib
locallib: sim/core/proto/api.pb.go
	go build -buildmode=c-shared -o wowsimforever.so --tags=with_db ./sim/lib/library.go

.PHONY: nixlib
nixlib: sim/core/proto/api.pb.go
	GOOS=linux GOARCH=amd64 GOAMD64=v2 go build -buildmode=c-shared -o wowsimforever-linux.so --tags=with_db ./sim/lib/library.go

.PHONY: winlib
winlib: sim/core/proto/api.pb.go
	GOOS=windows GOARCH=amd64 GOAMD64=v2 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc go build -buildmode=c-shared -o wowsimforever-windows.dll --tags=with_db ./sim/lib/library.go

.PHONY: simdb
simdb: sim/core/items/all_items.go sim/core/proto/api.pb.go

# $(abspath) is make's own lexical resolver: unlike `realpath` it neither requires
# the path to exist nor follows symlinks. wowsims.db is gitignored and may well be
# a symlink to a sibling checkout's copy, and `realpath` would then hand db2tool
# THAT repo's database to overwrite.
CLIENTDATA_SETTINGS := $(abspath ./tools/database/generator-settings.json)
CLIENTDATAPTR_SETTINGS := $(abspath ./tools/database/ptr-generator-settings.json)
CLIENTDATA_OUTPUT   := $(abspath ./tools/database/wowsims.db)
# Extra db2tool flags. `make db DB2TOOL_FLAGS="--cdn --dbcache path/to/DBCache.bin"`
# reads the build off Blizzard's CDN instead of BaseDir (no install needed).
DB2TOOL_FLAGS ?=
# The WoW install `make db` and `make ptrdb` read, in place of the settings file's BaseDir.
# `make db WOW_DIR="/mnt/e/World of Warcraft"`, or export WOW_DIR once in your shell profile.
WOW_DIR ?=
ifneq ($(WOW_DIR),)
DB2TOOL_FLAGS += --basedir "$(WOW_DIR)"
endif
# CLASSES, RACIALS and SHARED choose what `make db`, `make ptrdb` and `make spelldata` take from the
# extracted build. `make db CLASSES=druid` takes the druid and keeps every other class as committed;
# `CLASSES=all` and `CLASSES=none` name every class or none. `RACIALS=1` takes the racials, and
# `SHARED=0` keeps the shared group as committed, so `CLASSES=none SHARED=0` takes the items alone.
# With none set, the run takes the default spell data groups. See docs/spell_data/partial-updates.md.
CLASSES ?=
RACIALS ?=
SHARED ?=
SPELLDATA_FLAGS := $(if $(CLASSES),-classes=$(CLASSES)) $(if $(filter 1 true yes,$(RACIALS)),-racials) $(if $(filter 0 false no,$(SHARED)),-shared=false)
GEN_DB_FLAGS := $(if $(CLASSES),-classes=$(CLASSES))
# `make db SOURCES=1` also takes the newest QuestieDB release and AllTheThings commit for the item sources. A source that
# fails keeps its committed file and does not stop the run. `make check-sources` then ends in an error.
SOURCES ?=
SOURCES_LOG := tools/database/sources.log
SOURCES_FAILED := tools/database/sources.failed
HOTFIX_CACHE_URL ?= https://storage.googleapis.com/raidbots-static/wow/forever/enUS/DBCache.bin
HOTFIX_CACHE := tools/db2tool/caches/DBCache-latest.bin

# The spell store is regenerated before the item database, and the order is load-bearing: gen_db
# classifies every item and enchant proc from the store compiled into it, so running it against a
# refreshed game files and a stale store writes item files from last week's rows. gen_spelldata reads the
# store too, and writes nothing the sim does not compile against, so it is what may rewrite it.
.PHONY: db
db:
	@echo "Extracting game files data"
	go run ./tools/db2tool -s $(CLIENTDATA_SETTINGS) --output $(CLIENTDATA_OUTPUT) $(DB2TOOL_FLAGS)
ifneq ($(filter 1 true yes,$(SOURCES)),)
	-@$(MAKE) sources
endif
	@echo "Regenerating the spell store"
	go run ./tools/database/gen_spelldata $(SPELLDATA_FLAGS)
	@echo "Running DBC generation tool"
	go run tools/database/gen_db/*.go -outDir=./assets -gen=db $(GEN_DB_FLAGS)

# Takes the newest QuestieDB release and AllTheThings commit for the item sources, and ends in an error when one fails.
# It reads tools/database/wowsims.db, and `gen_db -gen=db` gives the sources to the items.
.PHONY: sources
sources:
	@echo "Updating the item sources"
	@rm -f $(SOURCES_FAILED)
	@go run ./tools/database/gen_db -outDir=./assets -gen=sources -latest > $(SOURCES_LOG) 2>&1 || touch $(SOURCES_FAILED); cat $(SOURCES_LOG)
	@$(MAKE) --no-print-directory check-sources

# Whether the last `make sources` took every source.
.PHONY: check-sources
check-sources:
	@test ! -e $(SOURCES_FAILED) || { echo "An item source failed and keeps its committed file: see $(SOURCES_LOG)"; exit 1; }

# What is generated from the extracted game files after `make db`. The base stats and spell tables read wowsims.db, the
# protos pick up the talent enums gen_db rewrites, and the TypeScript constants come from the regenerated Go. It calls
# gen_db for them, since `make go-to-ts` counts its outputs as up to date on a fresh checkout.
.PHONY: derived
derived:
	$(MAKE) basestats
	$(MAKE) spelldata
	$(MAKE) proto
	go run ./tools/database/gen_db -gen=go-to-ts

# Checks every outside source and takes what is new: the game build on Blizzard's CDN, raidbots' newest hotfixes,
# QuestieDB and AllTheThings. Then regenerates all that is generated from them, as the Update DB workflow does. It needs
# no WoW install. CLASSES, RACIALS and SHARED narrow it as they do `make db`. It ends in an error when an item source
# failed, with everything else updated.
.PHONY: update
update: sim/core/proto/api.pb.go binary_dist/dist.go
	mkdir -p $(dir $(HOTFIX_CACHE))
	curl -fsSL -o $(HOTFIX_CACHE) "$(HOTFIX_CACHE_URL)"
	$(MAKE) db SOURCES=1 DB2TOOL_FLAGS="--cdn --dbcache $(HOTFIX_CACHE) --carry-hotfixes"
	$(MAKE) derived
	$(MAKE) siml-names
	@cat $(SOURCES_LOG)
	@$(MAKE) --no-print-directory check-sources

# Decodes the icon of every item, enchant, consumable and spell the database names from the game files into the
# gitignored assets/icons, which the build copies beside the site. Reads the current build off Blizzard's CDN.
.PHONY: icons
icons: sim/core/proto/api.pb.go
	go run ./tools/icons

# Regenerates sim/<class>/spell_data_auto_gen.go from tools/database/wowsims.db, so it
# runs after `make db` and from the repo root.
.PHONY: spelldata
spelldata:
	go run ./tools/database/gen_spelldata $(SPELLDATA_FLAGS)

# Regenerates sim/core/base_stats_auto_gen.go and ui/sim/constants/mechanics.ts from
# the same numbers, so the sim and the UI cannot disagree about a rating conversion.
# Needs tools/database/wowsims.db, so it runs after `make db` and from the repo root.
.PHONY: basestats
basestats:
	python3 tools/base_stats_parser.py

# Same order as `db` above, and for the same reason.
.PHONY: ptrdb
ptrdb:
	@echo "Extracting game files data"
	go run ./tools/db2tool -s $(CLIENTDATAPTR_SETTINGS) --output $(CLIENTDATA_OUTPUT) $(DB2TOOL_FLAGS)
	@echo "Regenerating the spell store"
	go run ./tools/database/gen_spelldata $(SPELLDATA_FLAGS)
	@echo "Running DBC generation tool"
	go run tools/database/gen_db/*.go -outDir=./assets -gen=db $(GEN_DB_FLAGS)

# The same order as `db`, and for the same reason: this rule depends on tools/database/*.go, so a
# change to the store generator triggers it, and gen_db has to read a store written by that change.
sim/core/items/all_items.go: $(call rwildcard,tools/database,*.go) $(call rwildcard,sim/core/proto,*.go)
	@test -f tools/database/wowsims.db || { \
		echo "ERROR: tools/database/wowsims.db is missing (gitignored, produced by 'make db')."; \
		echo "Run 'make db' to extract it from a local WoW install."; \
		exit 1; }
	@test -f tools/db2tool/listfile.csv || { \
		echo "tools/db2tool/listfile.csv is missing, downloading it..."; \
		curl -fL -o tools/db2tool/listfile.csv https://github.com/wowdev/wow-listfile/releases/latest/download/community-listfile.csv; }
	@echo "Regenerating the spell store"
	go run ./tools/database/gen_spelldata
	go run tools/database/gen_db/*.go -outDir=./assets -gen=db

# Syncs the HiGHS solver artifacts from the pinned npm `highs` package: copies its wasm to
# ui/worker/highs.wasm (which the Go backend go:embeds) and regenerates the minified-name map the
# wazero host looks its imports and exports up through. Run after changing the pinned version in
# package.json, and commit both outputs. TestHiGHSArtifactsMatchPinnedVersion fails if you don't.
.PHONY: update-highs
update-highs: node_modules
	go run ./tools/gen_highs

.PHONY: test
test: $(OUT_DIR)/lib.wasm.gz binary_dist/dist.go
	GOARCH=amd64 go test --tags=with_db ./sim/...

# The gates to run before a commit, cut to what the branch changes against origin/master. FULL=1 runs every one with no
# cut, BASE=<ref> compares with another ref, and JOBS=<n> (4) is how many cores the Go ones take.
# tools/gates.sh has the rules.
.PHONY: gates
gates:
	@FULL=$(FULL) BASE=$(BASE) JOBS=$(JOBS) bash tools/gates.sh

.PHONY: update-tests
update-tests:
	find . -name "*.results" -type f -delete
	find . -name "*.results.tmp" -exec bash -c 'cp "$$1" "$${1%.results.tmp}".results' _ {} \;

# Names the generated spell data files that are not what tools/database/gen_spelldata writes
# today, and writes nothing. Exits 1 with the paths when the committed files have drifted, which a
# game files update or a hand edit both do. A spell data group the inputs record on a different game
# build from the database's is printed as not ported, and the check still passes. Needs tools/database/wowsims.db.
.PHONY: spelldata-check
spelldata-check:
	go run ./tools/database/gen_spelldata -check

.PHONY: skills-check
skills-check:
	@fail=0; for d in .github/skills/*/; do sh .github/skills/check_paths.sh "$$d" || fail=1; done; \
		sh .github/skills/check_evidence.sh || fail=1; exit $$fail

.PHONY: fmt
fmt: tsfmt
	gofmt -w ./sim
	gofmt -w ./tools

.PHONY: tsfmt
tsfmt:
	npx oxfmt ui

# one time setup to install pre-commit hook for gofmt and npm install needed packages
setup:
	cp pre-commit .git/hooks
	chmod +x .git/hooks/pre-commit
	! command -v air && curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin || true
	npm run skills:install

# Host a local server, for dev testing
.PHONY: host
host: air $(OUT_DIR)/.dirstamp node_modules $(AUTO_GEN_FILES_TS)
ifeq ($(WATCH), 1)
	ulimit -n 10240 && air -tmp_dir "/tmp" -build.include_ext "go,ts,js,html" -build.bin "npx" -build.args_bin "http-server $(OUT_DIR)/.." -build.cmd "make" -build.exclude_dir "dist,node_modules,tools"
else
	# Intentionally serve one level up, so the local site has 'forever' as the first
	# directory just like github pages.
	npx http-server $(OUT_DIR)/..
endif

# The type checker vite starts is tsc --watch, a Go program: GOGC makes it collect sooner, and a check with a
# .tsbuildinfo to start from holds a third of the memory of a first one, so a checkout without it makes one before.
# TYPECHECK=0 starts no checker. Every spec page open, vite itself holds 350 MB under the heap cap and 700 MB without.
# SIM_PORT is the Go host's port, which the page sims on. Each checkout that runs one at the same time takes its own.
SIM_PORT ?= 3333
devmode: export SIM_PORT := $(SIM_PORT)
devmode: air devserver $(AUTO_GEN_FILES_TS)
ifeq ($(WATCH), 1)
	node vite.build-workers.mts & \
	{ [ "$(TYPECHECK)" = 0 ] || [ -f node_modules/.cache/tsconfig.tsbuildinfo ] || GOGC=25 node_modules/typescript/bin/tsc --noEmit --checkers 2 > /dev/null; \
		GOGC=25 NODE_OPTIONS="--max-old-space-size=512 $(NODE_OPTIONS)" npx vite serve --host; } &
	air -tmp_dir "/tmp" -build.include_ext "go,proto" -build.args_bin "--usefs=true --launch=false --wasm=false --host=localhost:$(SIM_PORT)" -build.bin "./wowsimforever$(BIN_EXT)" -build.cmd "make devserver" -build.exclude_dir "assets,dist,node_modules,ui,tools"
else
	./wowsimforever$(BIN_EXT) --usefs=true --launch=false --host=":$(SIM_PORT)"
endif

# `--watch` goes only when WATCH is set: util.parseArgs rejects `--watch=false` on a boolean option.
webworkers:
	node vite.build-workers.mts $(if $(WATCH),--watch,)

.PHONY: vscode-spelldata
vscode-spelldata:
	cd tools/vscode-spelldata && npm ci --no-audit --no-fund && npm run build

# The SIML extension: its panel bundles the site's APL model with the generated protos and tables and the root
# packages, and wowsimcli writes its grammar. The language server it starts, `wowsimcli siml lsp`, reads the name
# table at run time.
tools/vscode-apl/node_modules: tools/vscode-apl/package-lock.json
	cd tools/vscode-apl && npm ci --no-audit --no-fund
	touch $@

.PHONY: vscode-apl
vscode-apl: ui/generated/proto/api.ts $(AUTO_GEN_FILES_TS) sim/siml/names.json node_modules tools/vscode-apl/node_modules
	cd tools/vscode-apl && npm run build
	go run ./cmd/wowsimcli siml grammar -o .vscode/extensions/wowsims-apl/syntaxes/siml.tmLanguage.json

# The tree-sitter grammar of SIML, which the Zed extension (tools/zed-siml) colours with: regenerates the parser from
# grammar.js. `cd tools/tree-sitter-siml && npm run check` is CI's check of it.
tools/tree-sitter-siml/node_modules: tools/tree-sitter-siml/package-lock.json
	cd tools/tree-sitter-siml && npm ci --no-audit --no-fund
	touch $@

.PHONY: tree-sitter-siml
tree-sitter-siml: tools/tree-sitter-siml/node_modules
	cd tools/tree-sitter-siml && npm run generate
