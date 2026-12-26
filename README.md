# fripouille

`frip` helps one developer keep the tooling in their repositories in sync.

It finds the repositories under a folder, shows how their Makefiles and GitHub
settings compare, and keeps numbered versions of the parts they share. Improve a
shared part in one repository, and frip brings the others up to date, each on a
new branch for you to review, or in a pull request with `frip update --pr`. It never
touches your work in progress.

It is at an early stage. It expects your repositories to live under one folder
and to use make, the only build tool it handles for now.

## Example

Set frip up in the folder your repositories live in, register them, and see
which need attention:

```bash
cd ~/work
frip init
frip discover
frip status | yq '.by_instance | with_entries(select(.value.issues)) | map_values(.issues)'
```

```yaml
worker:
  - 'make .: unit go is behind (synced 1, latest 2)'
```

Then bring them up to date. frip shows each diff and asks first:

```bash
frip update
```

## Install

Requires `git` and Go 1.26+.

```bash
git clone https://github.com/gotofritz/fripouille.git
cd fripouille
make install    # installs frip to $(go env GOPATH)/bin, ~/go/bin by default
frip version
```

If `frip` is not found, add that folder to your `PATH`. There are also binaries
on the [releases page](https://github.com/gotofritz/fripouille/releases).

Install [yq](https://github.com/mikefarah/yq) too (`brew install yq`). It is
optional, but it is the easiest way to pick what you need out of frip's reports.

## Documentation

- [User guide](docs/user-guide.md): how frip works, how to do the usual tasks,
  and every command
- [Glossary](docs/glossary.md): the words frip uses
- [Contributing](CONTRIBUTING.md) [TBC]
- [Developer guide](docs/developer-guide.md) [TBC]

## License

[MIT](LICENSE)
