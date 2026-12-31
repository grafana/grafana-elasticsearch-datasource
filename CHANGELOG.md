# Changelog

## [12.10.1](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.10.0...v12.10.1) (2026-12-31)


### 🤖 Continuous Integration

* **pr-title:** don't cancel overlapping runs, so Renovate can automerge ([#531](https://github.com/grafana/grafana-elasticsearch-datasource/issues/531)) ([418302f](https://github.com/grafana/grafana-elasticsearch-datasource/commit/418302f000aa8d901deec8d9cbf6f1667d9b7a7a))
* read the Go version from go.mod ([#567](https://github.com/grafana/grafana-elasticsearch-datasource/issues/567)) ([cbae43d](https://github.com/grafana/grafana-elasticsearch-datasource/commit/cbae43dfa22badb67db7be2b30e5fe484935531d))
* **renovate:** remove the native auto-merge test rule ([#561](https://github.com/grafana/grafana-elasticsearch-datasource/issues/561)) ([2950e8b](https://github.com/grafana/grafana-elasticsearch-datasource/commit/2950e8b00263a7dd29748ee6a415ad384db75e5c))
* **renovate:** test native auto-merge on lock file maintenance PRs ([#558](https://github.com/grafana/grafana-elasticsearch-datasource/issues/558)) ([58a72d6](https://github.com/grafana/grafana-elasticsearch-datasource/commit/58a72d6fc572b2144974ec6b292772f440d362e3))
* **renovate:** turn on the Renovate automerge gate ([#532](https://github.com/grafana/grafana-elasticsearch-datasource/issues/532)) ([77e1622](https://github.com/grafana/grafana-elasticsearch-datasource/commit/77e1622f9cbb1e2cc44bb94d541bcf8add8ef5d6))

## [12.10.0](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.7...v12.10.0) (2026-12-16)


### 🎉 Features

* **elasticsearch:** add per-query index pattern override ([#333](https://github.com/grafana/grafana-elasticsearch-datasource/issues/333)) ([0bc63f9](https://github.com/grafana/grafana-elasticsearch-datasource/commit/0bc63f95ef9cdafa53fff38df2e9c8c8ed6ef01f))
* **elasticsearch:** evaluate feature flags against the host's OpenFeature endpoint ([#505](https://github.com/grafana/grafana-elasticsearch-datasource/issues/505)) ([2d8ba9c](https://github.com/grafana/grafana-elasticsearch-datasource/commit/2d8ba9c8f95de5482d0d9af27d7bb0daffd53368))


### 🐛 Bug Fixes

* **deps:** bump @grafana/aws-sdk to 0.13.1 for CVE-2026-4800 ([#525](https://github.com/grafana/grafana-elasticsearch-datasource/issues/525)) ([8665378](https://github.com/grafana/grafana-elasticsearch-datasource/commit/8665378dd6bed9499ecc65550d6d7b2dff31526b))
* **deps:** bump cross-spawn to 7.1.2 for CVE-2026-137199 ([#515](https://github.com/grafana/grafana-elasticsearch-datasource/issues/515)) ([a9c6f1a](https://github.com/grafana/grafana-elasticsearch-datasource/commit/a9c6f1a74ff49aaafee1de375ce85fa97aede863))
* **deps:** bump Go to 1.27.5 for six standard library advisories ([#527](https://github.com/grafana/grafana-elasticsearch-datasource/issues/527)) ([1ac3081](https://github.com/grafana/grafana-elasticsearch-datasource/commit/1ac30816cd58ea00e38b9912f30faaed5693c8f6))
* **deps:** update backend dependencies ([#503](https://github.com/grafana/grafana-elasticsearch-datasource/issues/503)) ([37793f3](https://github.com/grafana/grafana-elasticsearch-datasource/commit/37793f3e0fc9e6d515b0165b351b770a1d4fd47d))
* **elasticsearch:** refresh feature flags in the background and keep stale answers for at most 10 minutes ([#509](https://github.com/grafana/grafana-elasticsearch-datasource/issues/509)) ([e230880](https://github.com/grafana/grafana-elasticsearch-datasource/commit/e23088043fa75901348666aa1750043489d727f5))
* **esql:** apply the request time range to ES|QL queries in the backend ([#512](https://github.com/grafana/grafana-elasticsearch-datasource/issues/512)) ([d38576f](https://github.com/grafana/grafana-elasticsearch-datasource/commit/d38576fe90e8536bddda57d5187c7767e78c9a53))
* **esql:** resolve time range variables in ES|QL queries in the backend ([#514](https://github.com/grafana/grafana-elasticsearch-datasource/issues/514)) ([a9b73cc](https://github.com/grafana/grafana-elasticsearch-datasource/commit/a9b73ccd4cb217b93748b0f77ed902aeec5315bc))
* **esql:** return multi-valued columns as JSON ([#510](https://github.com/grafana/grafana-elasticsearch-datasource/issues/510)) ([91e06ef](https://github.com/grafana/grafana-elasticsearch-datasource/commit/91e06ef080a8095697cdd761c4aa30b6b5f2847b))


### 🤖 Continuous Integration

* open create-plugin update PRs on a schedule ([#518](https://github.com/grafana/grafana-elasticsearch-datasource/issues/518)) ([575d746](https://github.com/grafana/grafana-elasticsearch-datasource/commit/575d746d984b16f8af8a6a13b2280f82036ef680))

## [12.9.7](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.6...v12.9.7) (2026-11-18)


### 🐛 Bug Fixes

* **security/unknown/:** update module golang.org/x/crypto to v0.59.0 [security] ([#499](https://github.com/grafana/grafana-elasticsearch-datasource/issues/499)) ([977c829](https://github.com/grafana/grafana-elasticsearch-datasource/commit/977c8294ccc9bec939781b55276a853a000da29e))


### 🤖 Continuous Integration

* let a bundled-image dispatch opt out of the per-merge frontend ([#451](https://github.com/grafana/grafana-elasticsearch-datasource/issues/451)) ([717b4e0](https://github.com/grafana/grafana-elasticsearch-datasource/commit/717b4e0b401fd1b76da76684f305eaada3f09a09))

## [12.9.6](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.5...v12.9.6) (2026-11-10)


### 🐛 Bug Fixes

* **elasticsearch:** cap the number of indices a dynamic index pattern can expand to
* **elasticsearch:** validate resource proxy path and method

## [12.9.5](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.4...v12.9.5) (2026-10-30)


### 🐛 Bug Fixes

* gRPC deadlock that freezes the plugin connection under load ([#464](https://github.com/grafana/grafana-elasticsearch-datasource/issues/464)) ([8f4088d](https://github.com/grafana/grafana-elasticsearch-datasource/commit/8f4088d3ebb945fbcc04d2ceeca4f065b8b90f73))

## [12.9.4](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.3...v12.9.4) (2026-10-29)


### 🐛 Bug Fixes

* **deps:** update backend dependencies ([#461](https://github.com/grafana/grafana-elasticsearch-datasource/issues/461)) ([37c1463](https://github.com/grafana/grafana-elasticsearch-datasource/commit/37c14634b9f020721c36136ed347d5d24b2ac16f))

## [12.9.3](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.2...v12.9.3) (2026-10-21)


### 🐛 Bug Fixes

* **deps:** update backend dependencies ([#447](https://github.com/grafana/grafana-elasticsearch-datasource/issues/447)) ([bd49cf5](https://github.com/grafana/grafana-elasticsearch-datasource/commit/bd49cf5a13f565b24a296e3f01ad6fe648217c37))
* **esql:** return unsigned_long and counter columns as exact numbers ([#444](https://github.com/grafana/grafana-elasticsearch-datasource/issues/444)) ([003af11](https://github.com/grafana/grafana-elasticsearch-datasource/commit/003af1143bb578abb382db0f23948144ce84a9fe))
* shift+enter not running the query in the Lucene field ([#449](https://github.com/grafana/grafana-elasticsearch-datasource/issues/449)) ([1c76e4f](https://github.com/grafana/grafana-elasticsearch-datasource/commit/1c76e4f44b651e9cea62101d3cf8b5b1710a62c7))

## [12.9.2](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.1...v12.9.2) (2026-10-06)


### 🐛 Bug Fixes

* **deps:** bump transitive npm packages for CVE remediation ([#446](https://github.com/grafana/grafana-elasticsearch-datasource/issues/446)) ([5fdcd87](https://github.com/grafana/grafana-elasticsearch-datasource/commit/5fdcd87383043f05453f54a7b8d4746b88719e33))


### 🤖 Continuous Integration

* **e2e:** add quarantine split to nightly cloud E2E ([#441](https://github.com/grafana/grafana-elasticsearch-datasource/issues/441)) ([486d99f](https://github.com/grafana/grafana-elasticsearch-datasource/commit/486d99fd66bbd0cf811bb2342adbff60b48249ba))

## [12.9.1](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.9.0...v12.9.1) (2026-09-28)


### 🐛 Bug Fixes

* disable gcs upload ([#437](https://github.com/grafana/grafana-elasticsearch-datasource/issues/437)) ([38603a4](https://github.com/grafana/grafana-elasticsearch-datasource/commit/38603a47144a1cdc2098c7ac5f42aa5a38a1822c))
* emit Elasticsearch sort as an ordered array ([#434](https://github.com/grafana/grafana-elasticsearch-datasource/issues/434)) ([c207a89](https://github.com/grafana/grafana-elasticsearch-datasource/commit/c207a89676e0ca00e838e407906f8133200b8237))


### ✅ Tests

* **e2e:** warm the Cloud PDC query path and stop matching superseded Explore responses ([#436](https://github.com/grafana/grafana-elasticsearch-datasource/issues/436)) ([364b257](https://github.com/grafana/grafana-elasticsearch-datasource/commit/364b2576a110a5e79be0fe7a248ae8abd603b639))

## [12.9.0](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.8.2...v12.9.0) (2026-09-16)


### 🎉 Features

* **logs:** dataplane LogLines compliance behind the elasticsearch.logs-dataplane GOFF flag ([#316](https://github.com/grafana/grafana-elasticsearch-datasource/issues/316)) ([a92e9c7](https://github.com/grafana/grafana-elasticsearch-datasource/commit/a92e9c7ad75863999a4f5248c136e5fc211b5511))


### 🤖 Continuous Integration

* forward the bundled pipeline's ref input on manual dispatch ([#427](https://github.com/grafana/grafana-elasticsearch-datasource/issues/427)) ([2a81451](https://github.com/grafana/grafana-elasticsearch-datasource/commit/2a814512e9f18e9d95664210687132267819d78a))

## [12.8.2](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.8.1...v12.8.2) (2026-09-09)


### 🐛 Bug Fixes

* **deps:** bump transitive npm packages for CVE remediation ([#431](https://github.com/grafana/grafana-elasticsearch-datasource/issues/431)) ([13a444f](https://github.com/grafana/grafana-elasticsearch-datasource/commit/13a444f766370bce3f254d3530e7c5cb68b386dd))
* **deps:** update backend dependencies ([#429](https://github.com/grafana/grafana-elasticsearch-datasource/issues/429)) ([030d4fa](https://github.com/grafana/grafana-elasticsearch-datasource/commit/030d4fa8385cced31f6354ddd86573b435f2e8b2))


### 🤖 Continuous Integration

* ship every merge to dev0 through the bundled pipeline ([#425](https://github.com/grafana/grafana-elasticsearch-datasource/issues/425)) ([b029d3d](https://github.com/grafana/grafana-elasticsearch-datasource/commit/b029d3def9a14f0a3ca8a9d39aa45ce139726585))
* trigger the full bundled rollout when a release is published ([#423](https://github.com/grafana/grafana-elasticsearch-datasource/issues/423)) ([c34adc8](https://github.com/grafana/grafana-elasticsearch-datasource/commit/c34adc84395470d9e396cc04cce90cd4ff356663))

## [12.8.1](https://github.com/grafana/grafana-elasticsearch-datasource/compare/v12.8.0...v12.8.1) (2026-08-27)


### 🐛 Bug Fixes

* **e2e:** make the nightly Cloud E2E suite run on the shared instance ([#415](https://github.com/grafana/grafana-elasticsearch-datasource/issues/415)) ([8494bd8](https://github.com/grafana/grafana-elasticsearch-datasource/commit/8494bd8346362fbbd8954db0ae3f3ac17ce94309))
* **e2e:** resolve the auth state file from GRAFANA_ADMIN_USER ([#413](https://github.com/grafana/grafana-elasticsearch-datasource/issues/413)) ([f1fa900](https://github.com/grafana/grafana-elasticsearch-datasource/commit/f1fa9008cb09be4212a580d26327d3f9cfbe1cdc))


### ♻️ Code Refactoring

* resolve typescript-eslint no-deprecated warnings across the frontend ([#408](https://github.com/grafana/grafana-elasticsearch-datasource/issues/408)) ([341448d](https://github.com/grafana/grafana-elasticsearch-datasource/commit/341448dcce7cdc988acbe10194d912c5ebf32e44))


### ✅ Tests

* **e2e:** tolerate live ingest and cold starts on the shared instance ([#422](https://github.com/grafana/grafana-elasticsearch-datasource/issues/422)) ([844d2b7](https://github.com/grafana/grafana-elasticsearch-datasource/commit/844d2b74729cf3913ffba68af33f7d6a72c6c643))


### 🤖 Continuous Integration

* add a dispatch-only caller for the bundled image pipeline ([#419](https://github.com/grafana/grafana-elasticsearch-datasource/issues/419)) ([b4a5aa1](https://github.com/grafana/grafana-elasticsearch-datasource/commit/b4a5aa15e0fa2c52afef60930a043089ab783ff2))
* enrol in release-please and conventional commits ([#417](https://github.com/grafana/grafana-elasticsearch-datasource/issues/417)) ([dc2605b](https://github.com/grafana/grafana-elasticsearch-datasource/commit/dc2605b45ca169b41b03feeb74673d6c64128447))
* onboard to the shared Cloud E2E workflow ([#411](https://github.com/grafana/grafana-elasticsearch-datasource/issues/411)) ([61fcb93](https://github.com/grafana/grafana-elasticsearch-datasource/commit/61fcb937545e9848387a82bdf075a13887c5cbeb))

## 12.8.0

- Feature: Support sum of max and max of max via sibling bucket aggregations [#364](https://github.com/grafana/grafana-elasticsearch-datasource/pull/364)
- Feature: Add option to preserve the query when switching between query types [#365](https://github.com/grafana/grafana-elasticsearch-datasource/pull/365)
- Feature: Detect cluster distribution and expose an active instance metric [#368](https://github.com/grafana/grafana-elasticsearch-datasource/pull/368)
- Feature: Remove `elasticsearchCrossClusterSearch` feature toggle, making cross-cluster search always available [#360](https://github.com/grafana/grafana-elasticsearch-datasource/pull/360)
- Fix: Stop the health check failing with 410 Gone on Elastic Cloud Serverless [#389](https://github.com/grafana/grafana-elasticsearch-datasource/pull/389)
- Fix: Keep numeric epoch keys as variable values for date buckets [#407](https://github.com/grafana/grafana-elasticsearch-datasource/pull/407)
- Fix: Widen auto interval when nested aggregations would exceed `max_buckets` [#386](https://github.com/grafana/grafana-elasticsearch-datasource/pull/386)
- Fix: Omit empty terms order object rejected by Elasticsearch [#387](https://github.com/grafana/grafana-elasticsearch-datasource/pull/387)
- Fix: Keep named `buckets_path` references in raw DSL `bucket_script` aggregations [#392](https://github.com/grafana/grafana-elasticsearch-datasource/pull/392)
- Fix: Stop interval macros consuming parenthesised text in search bodies [#391](https://github.com/grafana/grafana-elasticsearch-datasource/pull/391)
- Fix: Bound datasource instance gauge label values to known sets [#393](https://github.com/grafana/grafana-elasticsearch-datasource/pull/393)
- Fix: Restore monospace font in the Lucene query box [#395](https://github.com/grafana/grafana-elasticsearch-datasource/pull/395)
- Fix(esql): Validate queries before time-range injection can rewrite them [#394](https://github.com/grafana/grafana-elasticsearch-datasource/pull/394)
- Fix(esql): Detect PromQL metrics queries behind leading comments [#390](https://github.com/grafana/grafana-elasticsearch-datasource/pull/390)
- Refactor: Use macropro for backend macro interpolation [#367](https://github.com/grafana/grafana-elasticsearch-datasource/pull/367)
- Chore(e2e): Bump plugin-e2e to 3.10.0 and drop redundant flag override [#401](https://github.com/grafana/grafana-elasticsearch-datasource/pull/401)
- CI: Add stale issue and PR workflow [#382](https://github.com/grafana/grafana-elasticsearch-datasource/pull/382)
- CI: Use shared reusable stale workflow [#397](https://github.com/grafana/grafana-elasticsearch-datasource/pull/397)
- CI: Use shared reusable add-to-project workflow [#398](https://github.com/grafana/grafana-elasticsearch-datasource/pull/398)
- Dependency updates:
  - Chore(deps): Bump `@grafana/*` packages to v13.1.1 and update dependencies [#404](https://github.com/grafana/grafana-elasticsearch-datasource/pull/404)

## 12.7.0

- Feature: Remove `elasticsearchRawDSLQuery` and `elasticsearchESQLQuery` feature toggles — raw DSL and ES|QL editors are now always available [#358](https://github.com/grafana/grafana-elasticsearch-datasource/pull/358)
- Feature: Support PromQL source commands in ES|QL metrics queries [#332](https://github.com/grafana/grafana-elasticsearch-datasource/pull/332)
- Fix: Migrate legacy variable queries so template variables keep working [#231](https://github.com/grafana/grafana-elasticsearch-datasource/pull/231)
- Fix: Harden Elasticsearch backend against malformed responses and edge-case aggregations [#345](https://github.com/grafana/grafana-elasticsearch-datasource/pull/345)
- Fix: Include prereleases when matching ES version against metric ranges [#323](https://github.com/grafana/grafana-elasticsearch-datasource/pull/323)
- Fix: Load logs volume for raw DSL (Code editor) logs queries [#342](https://github.com/grafana/grafana-elasticsearch-datasource/pull/342)
- Fix: Align value with `key_as_string` for typed Elasticsearch bucket fields [#324](https://github.com/grafana/grafana-elasticsearch-datasource/pull/324)
- Fix: Word-wrap long Lucene queries instead of overflowing the input [#349](https://github.com/grafana/grafana-elasticsearch-datasource/pull/349)
- Fix: Show per-level breakdown in Explore logs volume [#326](https://github.com/grafana/grafana-elasticsearch-datasource/pull/326)
- Fix(esql): Inject time range when query contains template variables [#340](https://github.com/grafana/grafana-elasticsearch-datasource/pull/340)
- Refactor: Add frontend query validation layer [#276](https://github.com/grafana/grafana-elasticsearch-datasource/pull/276)
- Chore: Lock in UTC resolution for hourly index patterns in tests [#325](https://github.com/grafana/grafana-elasticsearch-datasource/pull/325)
- Chore: Use shared data-sources Renovate base preset [#354](https://github.com/grafana/grafana-elasticsearch-datasource/pull/354)
- CI: Add add-to-project workflow and remove issue_commands [#352](https://github.com/grafana/grafana-elasticsearch-datasource/pull/352)
- CI: Update plugin-ci-workflows [#348](https://github.com/grafana/grafana-elasticsearch-datasource/pull/348)
- Docs: Add signed commits requirement to CONTRIBUTING.md [#351](https://github.com/grafana/grafana-elasticsearch-datasource/pull/351)
- Dependency updates:
  - Fix(deps): Update grafana monorepo to v13 [#338](https://github.com/grafana/grafana-elasticsearch-datasource/pull/338)
  - Chore(deps): Update Node.js to v24.17.0 [#335](https://github.com/grafana/grafana-elasticsearch-datasource/pull/335)

## 12.6.5

- Fix: Preserve Lucene query when switching between metric aggregations [#328](https://github.com/grafana/grafana-elasticsearch-datasource/pull/328)
- Fix: Make `grafanaDependency` prerelease-inclusive in plugin.json [#314](https://github.com/grafana/grafana-elasticsearch-datasource/pull/314)
- Perf: Close idle HTTP connections when the datasource is disposed [#274](https://github.com/grafana/grafana-elasticsearch-datasource/pull/274)
- Chore: Bump grafanaDependency floor to >=12.2.0 [#312](https://github.com/grafana/grafana-elasticsearch-datasource/pull/312)
- Fix(deps): Update module github.com/grafana/grafana-plugin-sdk-go to v0.292.0 [#302](https://github.com/grafana/grafana-elasticsearch-datasource/pull/302)

## 12.6.4

- Fix: Replace Slate-based QueryField with Input to resolve panel-editor crash on Grafana 13.1+ [#310](https://github.com/grafana/grafana-elasticsearch-datasource/pull/310)
- Fix: Correctly render multi-field terms breakdown [#282](https://github.com/grafana/grafana-elasticsearch-datasource/pull/282)
- Chore: Security hardening sweep — dependency, Renovate, and GitHub Actions tightening; clears GO-2026-5026 and GO-2026-4918 [#304](https://github.com/grafana/grafana-elasticsearch-datasource/pull/304)
- Chore: Auto-audit hygiene fixes — Node `>=24` engines, supply-chain-hardened `.npmrc`, plugin scaffolding refresh [#308](https://github.com/grafana/grafana-elasticsearch-datasource/pull/308)
- CI: Bump plugin-ci-workflows to v8.0.1 (GATB token migration) [#292](https://github.com/grafana/grafana-elasticsearch-datasource/pull/292)
- Chore: Run externalised plugin in place of core in docker compose [#275](https://github.com/grafana/grafana-elasticsearch-datasource/pull/275)

## 12.6.3

- Chore: Update Go version to 1.26.3

## 12.6.2

- Chore: Update Go version to 1.26.2

## 12.6.1

- Chore: Update Go version to 1.26.1

## 12.6.0

- Feature: Experimental schema support for SQL querying

## 12.5.5

- Fix: Enable ForwardHTTPHeaders so OAuth identity is forwarded to Elasticsearch [#271](https://github.com/grafana/grafana-elasticsearch-datasource/pull/271)
- Feature: Automatically add a time range filter on ESQL queries when it's not provided [#261](https://github.com/grafana/grafana-elasticsearch-datasource/pull/261)
- Dependency updates:
  - Chore: Update dependency @grafana/data to v13.0.0 [#267](https://github.com/grafana/grafana-elasticsearch-datasource/pull/267) and previous versions
  - Chore: Update dependency @elastic/esql to v1.8.0 [#265](https://github.com/grafana/grafana-elasticsearch-datasource/pull/265) and previous versions
  - Chore: Update dependency @elastic/monaco-esql to v3.3.1 [#264](https://github.com/grafana/grafana-elasticsearch-datasource/pull/264)
  - Chore: Update dependency @swc/core to ^1.15.24 [#277](https://github.com/grafana/grafana-elasticsearch-datasource/pull/277)
  - Chore: Update dependency prettier to ^3.8.2 [#278](https://github.com/grafana/grafana-elasticsearch-datasource/pull/278) and previous versions
  - Chore: Update dependency eslint-webpack-plugin to v6 [#260](https://github.com/grafana/grafana-elasticsearch-datasource/pull/260)
  - Chore: Update dependency sass to v1.99.0 [#259](https://github.com/grafana/grafana-elasticsearch-datasource/pull/259)
  - Chore: Update dependency @playwright/test to ^1.59.1 [#257](https://github.com/grafana/grafana-elasticsearch-datasource/pull/257)
  - Fix(deps): Update module github.com/grafana/grafana-plugin-sdk-go to v0.291.1 [#262](https://github.com/grafana/grafana-elasticsearch-datasource/pull/262)
  - Fix(deps): Update module github.com/magefile/mage to v1.17.1 [#242](https://github.com/grafana/grafana-elasticsearch-datasource/pull/242)
  - Chore: Update module go.opentelemetry.io/otel/sdk to v1.43.0 [security] [#255](https://github.com/grafana/grafana-elasticsearch-datasource/pull/255)

## 12.5.4

- Build: Override plugin sdk's BuildAll to enable extra platforms [#245](https://github.com/grafana/grafana-elasticsearch-datasource/pull/245)
- Chore: Disable splashscreen to fix e2e tests [#246](https://github.com/grafana/grafana-elasticsearch-datasource/pull/246)
- Dependency updates:
  - Chore: Update dependency @grafana/data to v13.0.0-24126890812 [#250](https://github.com/grafana/grafana-elasticsearch-datasource/pull/250) and previous versions
  - Chore: Update dependency @elastic/esql to v1.7.0 [#230](https://github.com/grafana/grafana-elasticsearch-datasource/pull/230)
  - Chore: Update swc monorepo [#249](https://github.com/grafana/grafana-elasticsearch-datasource/pull/249)
  - Fix(deps): Update module github.com/magefile/mage to v1.17.0 [#237](https://github.com/grafana/grafana-elasticsearch-datasource/pull/237)

## 12.5.3

- Chore: Add linux/s390x and windows/arm64 targets to build [#220](https://github.com/grafana/grafana-elasticsearch-datasource/pull/220)
- Dependency updates:
  - Fix(deps): Update module github.com/grafana/grafana-plugin-sdk-go to v0.291.0 [#222](https://github.com/grafana/grafana-elasticsearch-datasource/pull/222)
  - Chore: Update dependency @grafana/data to v13.0.0-23914290240 [#233](https://github.com/grafana/grafana-elasticsearch-datasource/pull/233) and previous versions

## 12.5.2

- Feature: Add support for runtime fields [#189](https://github.com/grafana/grafana-elasticsearch-datasource/pull/189)
- Docs: Add README and CONTRIBUTING guide [#212](https://github.com/grafana/grafana-elasticsearch-datasource/pull/212)
- Dependency updates:
  - Chore: Update dependency @grafana/data to v13.0.0-23796392586 [#211](https://github.com/grafana/grafana-elasticsearch-datasource/pull/211) and previous versions
  - Chore: Update grafana monorepo [#173](https://github.com/grafana/grafana-elasticsearch-datasource/pull/173)
  - Chore: Update dependency @elastic/esql to v1.6.0 [#179](https://github.com/grafana/grafana-elasticsearch-datasource/pull/179)
  - Chore: Update dependency @swc/core to ^1.15.18 [#172](https://github.com/grafana/grafana-elasticsearch-datasource/pull/172)
  - Chore: Update dependency @swc/helpers to ^0.5.19 [#199](https://github.com/grafana/grafana-elasticsearch-datasource/pull/199)
  - Chore: Update npm to v11.12.1 [#200](https://github.com/grafana/grafana-elasticsearch-datasource/pull/200)

## 12.5.1

- Fix: Correctly support legacy template variables [#162](https://github.com/grafana/grafana-elasticsearch-datasource/pull/162)
- Fix: Raw query editor orderBy bug [#161](https://github.com/grafana/grafana-elasticsearch-datasource/pull/161)

## 12.5.0

- Feature: Add support for ES|QL queries [#124](https://github.com/grafana/grafana-elasticsearch-datasource/pull/124)
- Fix: Explicitly forward Content-Type header to upstream requests [#133](https://github.com/grafana/grafana-elasticsearch-datasource/pull/133)

## 12.4.3

- Fix: Add missing AWS authentication middleware
- Chore: Copy query editor options box from core [#104](https://github.com/grafana/grafana-elasticsearch-datasource/pull/104)
- Chore: Copy variable query editor support from core [#100](https://github.com/grafana/grafana-elasticsearch-datasource/pull/100)

## 12.4.2

- Initial release of the Elasticsearch data source as an external data source.
