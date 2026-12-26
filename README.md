# WoW Forever Simulator

Welcome to the WoW Forever simulator! If you have questions or are thinking about contributing, [join our discord](https://discord.gg/jJMPr9JWwx) to chat!

The primary goal of this project is to provide a framework that makes it easy to build a DPS sim for any class/spec, with a polished UI and accurate results. Each community will have ownership / responsibility over their portion of the sim, to ensure accuracy and that their community is represented.

This project is licensed with MIT license. We request that anyone using this software in their own project to make sure there is a user visible link back to the original project.

[Live sims can be found here.](https://wowsims.com/forever)

[Support our devs via Patreon.](https://www.patreon.com/wowsims)

## Downloading Sim

Links for latest Sim build:

- [Windows Sim](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_windows_amd64.zip) ([ARM](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_windows_arm64.zip))
- [MacOS Sim, Apple Silicon](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_darwin_arm64.zip) ([Intel](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_darwin_amd64.zip))
- [Linux Sim](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_linux_amd64.zip) ([ARM](https://github.com/wowsims/forever/releases/latest/download/wowsimforever_linux_arm64.zip))

The sim updates itself to the newest release when it starts. Start it with `-nvc` to turn that off.

Then unzip the downloaded file, then open the unzipped file to open the sim in your browser!

Alternatively, you can choose from a specific relase on the [Releases](https://github.com/wowsims/forever/releases) page and click the suitable link under "Assets"

The site, the downloaded sim and `wowsimcli` send crash reports, failed updates, logged warnings and errors, and a sample of timings (page loads, and your runs with their spec) to [Sentry](https://sentry.io). The report of a crashed sim includes your setup: gear, talents, rotation (with the names you gave its groups and variables), buffs, encounter and sim settings. Your character's name, the names in your encounter, your sim links and your IP address are left out. To turn this off for the downloaded sim and `wowsimcli`, set the environment variable `DO_NOT_TRACK=1` before you start them.

## Documentation

- [Installation Guide](docs/installation.md): Node 26 (`.nvmrc`), Go 1.27 (`go.mod`), then `npm install` and `make setup`
- [Development Commands](docs/commands.md)
- [Adding a New Sim](docs/adding_sim.md)
- [Consumables](docs/consumables.md)
- [The rotation at a cast end](docs/rotation.md)
- [Internationalization](docs/i18n_guide.md)
