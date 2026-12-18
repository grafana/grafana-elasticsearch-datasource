# Contributing

## Signed commits are required

> [!IMPORTANT]
> All commits must be [signed](https://docs.github.com/en/authentication/managing-commit-signature-verification/signing-commits) (GPG, SSH, or S/MIME) to be merged into this repository. Pull requests with unsigned commits will need to be re-committed with signatures before they can be merged.

Thank you for your interest in contributing to the Elasticsearch data source for Grafana! We welcome contributions from the community.

Feel free to [browse open issues](https://github.com/grafana/grafana-elasticsearch-datasource/issues) or open a new one. For more general guidance, see [Grafana's Contributing Guide](https://github.com/grafana/grafana/blob/main/CONTRIBUTING.md).

This project adheres to the [Grafana Code of Conduct](https://github.com/grafana/grafana/blob/main/CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## Prerequisites

- [Git](https://git-scm.com/)
- [Go](https://golang.org/dl/) (see [go.mod](go.mod) for the minimum required version)
- [Mage](https://magefile.org/)
- [Node.js LTS](https://nodejs.org)
- [npm](https://docs.npmjs.com/downloading-and-installing-node-js-and-npm) (see [package.json](package.json) for the minimum required version)
- [Docker](https://docs.docker.com/get-docker/)

## Frontend

1. Install dependencies:

   ```shell
   npm install
   ```

2. Build plugin in development mode and watch for changes:

   ```shell
   npm run dev
   ```

3. Build plugin in production mode:

   ```shell
   npm run build
   ```

4. Run frontend tests:

   ```shell
   npm run test:ci
   ```

## Backend

1. Build the backend binaries:

   ```shell
   mage -v
   ```

2. Run backend tests:

   ```shell
   go test ./pkg/...
   ```

If you touched data source settings, run `go generate ./pkg/schema/...` and commit the regenerated `.gen.json` artifacts.

## Local development environment

`npm run server` starts a single-node Elasticsearch instance and a Grafana instance with the plugin pre-provisioned:

```shell
npm run server
```

To start a specific Elasticsearch version:

```shell
ELASTICSEARCH_VERSION=8.17.0 npm run server
```

## E2E tests

```shell
npm run server
npm run e2e
```

Or, to install Playwright browsers first:

```shell
npx playwright install --with-deps
npm run server
npm run e2e
```

### Test quarantine

When a test defect is identified — a test that fails or flakes due to environment, timing, or selector issues rather than a real product bug — demote it with the `@quarantine` tag:

```ts
test('the flaky test', { tag: '@quarantine' }, async ({ page }) => {
  // ...
});
```

Quarantined tests are excluded from the Cloud gating run (`npm run e2e:cloud` and the in-Argo bench gate) and run separately in a non-gating quarantine suite. This keeps the release gate green while the defect is tracked.

Re-promote a test by removing `{ tag: '@quarantine' }` once the underlying issue is fixed.

See the [test-signal taxonomy](https://github.com/grafana/data-sources/blob/main/docs/testing/test-signal-taxonomy.md) for the full quarantine policy.

## Data Source Configuration Schema

`pkg/schema/dsconfig.json` describes the data source's `root`, `jsonData` and `secureJsonData` settings in a machine-readable form. It is the single source of truth for the configuration surface, consumed by provisioning tooling, docs and automation. The format is defined in [dsconfig](https://github.com/grafana/dsconfig/tree/main/dsconfig): see the [README](https://github.com/grafana/dsconfig/blob/main/dsconfig/README.md), [`schema.md`](https://github.com/grafana/dsconfig/blob/main/dsconfig/schema.md) and [`schema.json`](https://github.com/grafana/dsconfig/blob/main/dsconfig/schema.json).

The `$schema` URL in `dsconfig.json` is pinned to a tag. It must always match the `github.com/grafana/dsconfig/dsconfig` version in `go.mod`; bump them together.

### Layout

| File | Purpose |
| --- | --- |
| `pkg/schema/dsconfig.json` | The schema. Edit this. |
| `pkg/schema/dsconfig_test.go` | Conformance wiring and `SecureKeys`. |
| `pkg/schema/models/settings.go` | Test-only model of the `jsonData` keys. The backend parses `jsonData` into a map and does not use it. |
| `pkg/schema/*.gen.json` | Generated. Never hand-edit. The build copies them into `dist/schema/`. |

### Adding a new settings option

1. Declare the field in `dsconfig.json` under `fields` and add its id to `groups[].fieldRefs`. Ids follow `<target>_<key>`.
2. Add a struct field in `pkg/schema/models/settings.go` with a json tag equal to the schema `key`. Parity is enforced in both directions. Secrets are the exception: add the key to `SecureKeys` in `dsconfig_test.go` instead.
3. Run `go generate ./pkg/schema/...` and commit the regenerated files.
4. Run `go test ./pkg/schema/...`.

### When the conformance suite fails

- `SchemaArtifactInSync`: the `*.gen.json` files are stale. Run `go generate ./pkg/schema/...`.
- `JSONDataMatchesStruct` / `JSONDataTypesMatchStruct`: a `jsonData` key or its type differs between `dsconfig.json` and `models.DatasourceSettings`. Fix whichever side is wrong.
- `SecureValuesMatchLoadSettings`: `SecureKeys` and the schema's `secureJsonData` fields differ. Update `SecureKeys`.

## Release

Releases are automated with [release-please](https://github.com/googleapis/release-please). The version number and the changelog both come from commit messages, so there is nothing to edit by hand.

### What you do

Title your pull request as a [Conventional Commit](https://www.conventionalcommits.org/). The `PR Title` check enforces this, and because the repository squash-merges, the PR title becomes the commit subject that release-please reads.

| Prefix | Effect on the next release |
| --- | --- |
| `fix:` | patch version |
| `feat:` | minor version |
| `feat!:` (`!` before the colon in the pull request title) | major version |
| `chore:` | no release, hidden from the changelog |
| `docs:`, `test:`, `build:`, `ci:`, `refactor:`, `perf:`, `revert:` | no version bump, listed in the changelog |

### What happens next

1. release-please opens a `chore(main): release X.Y.Z` pull request and keeps it up to date as more commits land.
2. Merging that pull request creates the tag and the GitHub release, and publishes the plugin to the prod catalog.
3. Every other push to `main` publishes to the dev catalog instead.

### Do not

Do not edit the version in `package.json`, and do not write `CHANGELOG.md` entries by hand. release-please owns both files, and a manual edit puts `package.json` out of step with `.release-please-manifest.json`, which makes the next release pick a wrong version.

Pull requests merge through a merge queue, and the squash commit on `main` has only the pull request title. Footers in branch commits, such as `BREAKING CHANGE:` or `Release-As:`, don't reach release-please. To release a specific version, add a `BEGIN_COMMIT_OVERRIDE` block to the pull request description rather than editing the version. release-please uses the block in place of the commit message, so start the block with the title:

```text
BEGIN_COMMIT_OVERRIDE
chore(deps): update dependency foo to v2 (#1234)

Release-As: X.Y.Z
END_COMMIT_OVERRIDE
```
