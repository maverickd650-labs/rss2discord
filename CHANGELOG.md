# Changelog

## [0.21.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.20.0...v0.21.0) (2027-01-02)


### Features

* allow webhooks on Discord-compatible servers such as Fluxer ([#523](https://github.com/maverickd650-labs/rss2discord/issues/523)) ([e148dc5](https://github.com/maverickd650-labs/rss2discord/commit/e148dc553f0d7f8e8c27ff23a0c2b2ba8ab5d978))
* **chart:** pin the released chart's image to its digest ([#516](https://github.com/maverickd650-labs/rss2discord/issues/516)) ([6a00ebc](https://github.com/maverickd650-labs/rss2discord/commit/6a00ebc34c13c82d69b8989d56ca8ab125e80235))


### Bug Fixes

* **controller:** never let one feed's values fail the group's status write ([#504](https://github.com/maverickd650-labs/rss2discord/issues/504)) ([d8c5798](https://github.com/maverickd650-labs/rss2discord/commit/d8c5798ebeaef7c049137dd5b5916cfffad123ba))
* **controller:** stop an entry Discord rejects from blocking its feed ([#503](https://github.com/maverickd650-labs/rss2discord/issues/503)) ([fec5a6e](https://github.com/maverickd650-labs/rss2discord/commit/fec5a6e0618b5779c292289b9f806ae31e213672))
* **controller:** stop rejected or future-dated entries blocking a feed ([#508](https://github.com/maverickd650-labs/rss2discord/issues/508)) ([2f12a65](https://github.com/maverickd650-labs/rss2discord/commit/2f12a65aaf4d5bf7843cc990edcb169a92acd5d7))
* **controller:** wait as long as a feed's Retry-After asks ([#507](https://github.com/maverickd650-labs/rss2discord/issues/507)) ([90cea28](https://github.com/maverickd650-labs/rss2discord/commit/90cea2853780ad9734dec24f7c342222b9232264))


### Performance Improvements

* hold at most ten feeds in memory per reconcile ([#506](https://github.com/maverickd650-labs/rss2discord/issues/506)) ([30af49c](https://github.com/maverickd650-labs/rss2discord/commit/30af49cc71aaf109830b22322bd87a7b29e1f1e2))


### Code Refactoring

* **discord:** split up exchange and prepareRequest ([#524](https://github.com/maverickd650-labs/rss2discord/issues/524)) ([4f5bf73](https://github.com/maverickd650-labs/rss2discord/commit/4f5bf73c5cde135ed9a04abbea99c500363da88f))


### Documentation

* rewrite the AI guidance files as short, path-scoped rules ([#525](https://github.com/maverickd650-labs/rss2discord/issues/525)) ([1e4e6fd](https://github.com/maverickd650-labs/rss2discord/commit/1e4e6fdb5dcc23221b9d1f15e2ba65ea43425fe8))


### Continuous Integration

* **github-action:** Update action jdx/mise-action (v5.6.2 → v5.7.0) ([#513](https://github.com/maverickd650-labs/rss2discord/issues/513)) ([812c100](https://github.com/maverickd650-labs/rss2discord/commit/812c1004e3ce5f2f2bfcb1fab38e3115a223e85e))
* **github-action:** Update action jdx/mise-action (v5.7.0 → v5.7.1) ([#518](https://github.com/maverickd650-labs/rss2discord/issues/518)) ([6bd47a8](https://github.com/maverickd650-labs/rss2discord/commit/6bd47a8b06fee6c43605f15f0ae624e2ff0fd66e))
* **github-action:** Update action jdx/mise-action (v5.7.1 → v5.8.0) ([#522](https://github.com/maverickd650-labs/rss2discord/issues/522)) ([7e62656](https://github.com/maverickd650-labs/rss2discord/commit/7e62656046e4ec05c58974dea6e21f7917c63823))
* **github-action:** Update action jdx/mise-action (v5.8.0 → v5.9.0) ([#526](https://github.com/maverickd650-labs/rss2discord/issues/526)) ([ab59ece](https://github.com/maverickd650-labs/rss2discord/commit/ab59ece3c09f9fe39d7c1477787989137cf25414))


### Miscellaneous Chores

* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.40.1 → v2.40.2) ([#511](https://github.com/maverickd650-labs/rss2discord/issues/511)) ([00fa8ef](https://github.com/maverickd650-labs/rss2discord/commit/00fa8effea32460bb6c65fd99af7f18f8be99089))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.40.2 → v2.40.3) ([#514](https://github.com/maverickd650-labs/rss2discord/issues/514)) ([74784e0](https://github.com/maverickd650-labs/rss2discord/commit/74784e09a13ea19723e1da7b04e6391969782862))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.40.3 → v2.40.4) ([#517](https://github.com/maverickd650-labs/rss2discord/issues/517)) ([8dd3ca3](https://github.com/maverickd650-labs/rss2discord/commit/8dd3ca394bc13aace18e24b448a29a5d4a629f57))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.40.4 → v2.41.1) ([#521](https://github.com/maverickd650-labs/rss2discord/issues/521)) ([245e5f3](https://github.com/maverickd650-labs/rss2discord/commit/245e5f33c185a11c9a1c6ee2d5361b8574a6a426))
* **deps:** Update module github.com/onsi/gomega (v1.47.2 → v1.47.3) ([#510](https://github.com/maverickd650-labs/rss2discord/issues/510)) ([92d2963](https://github.com/maverickd650-labs/rss2discord/commit/92d2963a922f863959df966f66635eeac68bbbfe))
* **deps:** Update module github.com/onsi/gomega (v1.47.3 → v1.47.4) ([#512](https://github.com/maverickd650-labs/rss2discord/issues/512)) ([244ba08](https://github.com/maverickd650-labs/rss2discord/commit/244ba08a05c71e7195b61878f006f279fd297dab))
* **deps:** Update module github.com/onsi/gomega (v1.47.4 → v1.47.5) ([#515](https://github.com/maverickd650-labs/rss2discord/issues/515)) ([de20ab5](https://github.com/maverickd650-labs/rss2discord/commit/de20ab511addc18468fd47a366835834302e2e54))
* **deps:** Update module github.com/onsi/gomega (v1.47.5 → v1.47.7) ([#520](https://github.com/maverickd650-labs/rss2discord/issues/520)) ([c103c61](https://github.com/maverickd650-labs/rss2discord/commit/c103c611b6e93356de9a1b0dd7af7564e73c9bd7))
* **deps:** Update module k8s.io/utils (0fdc4ec → df350c7) ([#519](https://github.com/maverickd650-labs/rss2discord/issues/519)) ([d5ade54](https://github.com/maverickd650-labs/rss2discord/commit/d5ade54fbf24c4413eeb94ac348f97dbc907b435))
* **github-release:** Update release github:go-gremlins/gremlins (0.10.1 → v0.10.2) ([#509](https://github.com/maverickd650-labs/rss2discord/issues/509)) ([9c5a025](https://github.com/maverickd650-labs/rss2discord/commit/9c5a0258a91612b5804f092788bd345f1156d7fe))

## [0.20.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.19.2...v0.20.0) (2026-12-23)


### Features

* **deps:** update dependency kubectl (1.37.4 → 1.38.0) ([#489](https://github.com/maverickd650-labs/rss2discord/issues/489)) ([d72cbe3](https://github.com/maverickd650-labs/rss2discord/commit/d72cbe3d40fa8fd6aec7a1c0403c9f41cefd462e))
* **deps:** update dependency promtool (3.16.0 → 3.17.0) ([#482](https://github.com/maverickd650-labs/rss2discord/issues/482)) ([f01cddf](https://github.com/maverickd650-labs/rss2discord/commit/f01cddf2d4e4d3fb32f56f0edce20655d5a7518a))


### Bug Fixes

* **deps:** update dependency kubectl (1.37.3 → 1.37.4) ([#478](https://github.com/maverickd650-labs/rss2discord/issues/478)) ([2046e6e](https://github.com/maverickd650-labs/rss2discord/commit/2046e6e92cd8b888cf4da4d7190ab0c367192347))
* **go:** Update Go toolchain ([#471](https://github.com/maverickd650-labs/rss2discord/issues/471)) ([53670d6](https://github.com/maverickd650-labs/rss2discord/commit/53670d6cc5fb67639f9dcad47fd6164fdae2f7a3))
* **go:** Update image golang (5f1b98f → 6c84d96) ([#460](https://github.com/maverickd650-labs/rss2discord/issues/460)) ([9c0ba9e](https://github.com/maverickd650-labs/rss2discord/commit/9c0ba9e2cf6234b4a3fcc6b69257869cfcd227f4))
* **go:** Update image golang (69a6673 → 3e9fdd8) ([#497](https://github.com/maverickd650-labs/rss2discord/issues/497)) ([cb29893](https://github.com/maverickd650-labs/rss2discord/commit/cb29893ae2d28c1a32b623dc4c99d84c5bec3c92))
* **go:** Update image golang (a9a4851 → 69a6673) ([#481](https://github.com/maverickd650-labs/rss2discord/issues/481)) ([05e3bcc](https://github.com/maverickd650-labs/rss2discord/commit/05e3bcc7cb581e998a5b01b16beb1f1e7319c65e))
* **go:** Update image golang (d5a38a7 → a9a4851) ([#472](https://github.com/maverickd650-labs/rss2discord/issues/472)) ([7b3ed61](https://github.com/maverickd650-labs/rss2discord/commit/7b3ed6132fb0ad494938558fcb8ecbced9d4310a))


### Continuous Integration

* **github-action:** Update action actions/create-github-app-token (v3.4.0 → v3.5.0) ([#496](https://github.com/maverickd650-labs/rss2discord/issues/496)) ([cc6dba1](https://github.com/maverickd650-labs/rss2discord/commit/cc6dba120d5d396f11ab6e29b55c5b3389fd1e5a))
* **github-action:** Update action codecov/codecov-action (v7.1.1 → v7.2.0) ([#500](https://github.com/maverickd650-labs/rss2discord/issues/500)) ([09ed738](https://github.com/maverickd650-labs/rss2discord/commit/09ed73879b49f3bc5c6f54e2cbc9735aabd64ca2))
* **github-action:** Update action github/codeql-action (v4.39.5 → v4.39.6) ([#484](https://github.com/maverickd650-labs/rss2discord/issues/484)) ([4aa9c9f](https://github.com/maverickd650-labs/rss2discord/commit/4aa9c9fe12fb9638502a243b8909ec4b672fd68c))
* **github-action:** Update action github/codeql-action (v4.39.6 → v4.39.7) ([#493](https://github.com/maverickd650-labs/rss2discord/issues/493)) ([a406320](https://github.com/maverickd650-labs/rss2discord/commit/a4063204e47dab6bf835979d3cc8688d1869377e))
* **github-action:** Update action googleapis/release-please-action (v5.0.0 → v5.0.1) ([#473](https://github.com/maverickd650-labs/rss2discord/issues/473)) ([fc5b6cd](https://github.com/maverickd650-labs/rss2discord/commit/fc5b6cd54cdddae9eac5c3a619c526b01feef92e))
* **github-action:** Update action googleapis/release-please-action (v5.0.1 → v5.0.2) ([#486](https://github.com/maverickd650-labs/rss2discord/issues/486)) ([c153581](https://github.com/maverickd650-labs/rss2discord/commit/c1535812361d84e1076e2b47b05775bd3944d55d))
* **github-action:** Update action googleapis/release-please-action (v5.0.2 → v5.0.4) ([#491](https://github.com/maverickd650-labs/rss2discord/issues/491)) ([58835fb](https://github.com/maverickd650-labs/rss2discord/commit/58835fbaec2bed6dbf2ad84890e86969351bd44e))
* **github-action:** Update action jdx/mise-action (v5.3.0 → v5.4.0) ([#463](https://github.com/maverickd650-labs/rss2discord/issues/463)) ([856ad51](https://github.com/maverickd650-labs/rss2discord/commit/856ad51a444f2a2d950c62b0dbd382c5ad8e61e3))
* **github-action:** Update action jdx/mise-action (v5.4.0 → v5.5.0) ([#466](https://github.com/maverickd650-labs/rss2discord/issues/466)) ([a9753a9](https://github.com/maverickd650-labs/rss2discord/commit/a9753a944901c10afb31e9c17e1cb1f951a2cae5))
* **github-action:** Update action jdx/mise-action (v5.5.0 → v5.6.0) ([#477](https://github.com/maverickd650-labs/rss2discord/issues/477)) ([b08e75f](https://github.com/maverickd650-labs/rss2discord/commit/b08e75fe635ae0631801660cc0c32d3f70f5c935))
* **github-action:** Update action jdx/mise-action (v5.6.0 → v5.6.2) ([#490](https://github.com/maverickd650-labs/rss2discord/issues/490)) ([5d784b0](https://github.com/maverickd650-labs/rss2discord/commit/5d784b09e63d158f78e3fe64d0de84edb31edea7))
* **lint:** Update golangci-lint ([#479](https://github.com/maverickd650-labs/rss2discord/issues/479)) ([21d7b0b](https://github.com/maverickd650-labs/rss2discord/commit/21d7b0b9b115f141a56396fb20039a4b7f4a17d2))
* **renovate:** hold Kubernetes minor updates for approval ([#502](https://github.com/maverickd650-labs/rss2discord/issues/502)) ([f61f022](https://github.com/maverickd650-labs/rss2discord/commit/f61f02267abae19690ad9ee0203f25148989e5a3))


### Miscellaneous Chores

* **deps:** lock file maintenance ([#459](https://github.com/maverickd650-labs/rss2discord/issues/459)) ([ecf84fe](https://github.com/maverickd650-labs/rss2discord/commit/ecf84fe1b021d63a051e70e88075708fa330caf5))
* **deps:** Update kubernetes monorepo (v0.37.3 → v0.37.4) ([#483](https://github.com/maverickd650-labs/rss2discord/issues/483)) ([08e3887](https://github.com/maverickd650-labs/rss2discord/commit/08e3887821c14c1f2d20a18a29046c436618b2bb))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.34.0 → v2.35.0) ([#464](https://github.com/maverickd650-labs/rss2discord/issues/464)) ([d251d7f](https://github.com/maverickd650-labs/rss2discord/commit/d251d7fec0d0c5ed0ade37ffc59031bfdf62d949))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.35.0 → v2.36.0) ([#474](https://github.com/maverickd650-labs/rss2discord/issues/474)) ([74cbf2e](https://github.com/maverickd650-labs/rss2discord/commit/74cbf2e932fe8d248369614b569a98714ded5303))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.36.0 → v2.37.0) ([#488](https://github.com/maverickd650-labs/rss2discord/issues/488)) ([f0de678](https://github.com/maverickd650-labs/rss2discord/commit/f0de6781dfb2c6563ef8124751675d7ffb379cbf))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.37.0 → v2.39.1) ([#495](https://github.com/maverickd650-labs/rss2discord/issues/495)) ([b3d5662](https://github.com/maverickd650-labs/rss2discord/commit/b3d5662e8e227726f22afac4992780e566cc9add))
* **deps:** Update module github.com/onsi/ginkgo/v2 (v2.39.1 → v2.40.1) ([#499](https://github.com/maverickd650-labs/rss2discord/issues/499)) ([2015243](https://github.com/maverickd650-labs/rss2discord/commit/20152432bfaf72f70a0ed087840a91751b83397f))
* **deps:** Update module github.com/onsi/gomega (v1.44.0 → v1.45.0) ([#475](https://github.com/maverickd650-labs/rss2discord/issues/475)) ([7fbde2a](https://github.com/maverickd650-labs/rss2discord/commit/7fbde2aab3c3fb3c34d4c4bde7c3144af1931741))
* **deps:** Update module github.com/onsi/gomega (v1.45.0 → v1.47.1) ([#494](https://github.com/maverickd650-labs/rss2discord/issues/494)) ([c2871b8](https://github.com/maverickd650-labs/rss2discord/commit/c2871b880d37798ea74b4b3087eb125da5ba5b90))
* **deps:** Update module go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp (v0.72.0 → v0.73.0) ([#467](https://github.com/maverickd650-labs/rss2discord/issues/467)) ([d9f9819](https://github.com/maverickd650-labs/rss2discord/commit/d9f98193718a0ee312e4619787cf6d4bc1c55907))
* **deps:** Update module golang.org/x/net (v0.63.0 → v0.65.0) ([#476](https://github.com/maverickd650-labs/rss2discord/issues/476)) ([ec49330](https://github.com/maverickd650-labs/rss2discord/commit/ec49330fb582dec9ae12dbe023133ee4052f0b0c))
* **deps:** Update module golang.org/x/tools (v0.53.0 → v0.54.0) ([#480](https://github.com/maverickd650-labs/rss2discord/issues/480)) ([a8e7c85](https://github.com/maverickd650-labs/rss2discord/commit/a8e7c854e1b82df51f344c55371d845250032676))
* **deps:** Update module k8s.io/utils (229abab → 0fdc4ec) ([#485](https://github.com/maverickd650-labs/rss2discord/issues/485)) ([9412d1e](https://github.com/maverickd650-labs/rss2discord/commit/9412d1e85c7684ca939657af6dcae7143376a153))
* **deps:** Update module k8s.io/utils (ca04ba5 → 229abab) ([#469](https://github.com/maverickd650-labs/rss2discord/issues/469)) ([01a57df](https://github.com/maverickd650-labs/rss2discord/commit/01a57dfea0486ae9a64b9b407d5bb2015c066315))
* **deps:** Update opentelemetry-go monorepo (v1.47.0 → v1.48.0) ([#465](https://github.com/maverickd650-labs/rss2discord/issues/465)) ([2ed27c5](https://github.com/maverickd650-labs/rss2discord/commit/2ed27c54ddf85bf636db0756a7081d2a9b1b6cc8))
* **github-release:** Update release cosign (3.1.6 → 3.1.7) ([#492](https://github.com/maverickd650-labs/rss2discord/issues/492)) ([aae8e2b](https://github.com/maverickd650-labs/rss2discord/commit/aae8e2b3d24b3bdc7bad667e98f719e3b49dcf38))
* **github-release:** Update release github:go-gremlins/gremlins (0.6.0 → v0.7.0) ([#462](https://github.com/maverickd650-labs/rss2discord/issues/462)) ([b4ea3e7](https://github.com/maverickd650-labs/rss2discord/commit/b4ea3e7e824a10b4237f5280381f5f2d751f744b))
* **github-release:** Update release github:go-gremlins/gremlins (0.7.0 → v0.10.1) ([#487](https://github.com/maverickd650-labs/rss2discord/issues/487)) ([b0e72a1](https://github.com/maverickd650-labs/rss2discord/commit/b0e72a15fc9641e7da3cc846fd72969f64fa80ce))
* **github-release:** Update release helm (4.3.2 → 4.3.3) ([#470](https://github.com/maverickd650-labs/rss2discord/issues/470)) ([8d0e158](https://github.com/maverickd650-labs/rss2discord/commit/8d0e1582c7685fbc3846bce92d1d0e1c2e15936e))
* **mise:** record kubebuilder's unsupported platform in mise.lock ([#501](https://github.com/maverickd650-labs/rss2discord/issues/501)) ([0dc074f](https://github.com/maverickd650-labs/rss2discord/commit/0dc074f09d8718efe304fa3d3dc506861e3b92a2))

## [0.19.2](https://github.com/maverickd650-labs/rss2discord/compare/v0.19.1...v0.19.2) (2026-11-26)


### Bug Fixes

* **container:** update image gcr.io/distroless/static (aafe993 → 8ce6dd8) ([#451](https://github.com/maverickd650-labs/rss2discord/issues/451)) ([905a0b5](https://github.com/maverickd650-labs/rss2discord/commit/905a0b515332b30051cdf4d27db30d99827cb697))
* **deps:** update dependency kubectl (1.37.2 → 1.37.3) ([#455](https://github.com/maverickd650-labs/rss2discord/issues/455)) ([80d9dce](https://github.com/maverickd650-labs/rss2discord/commit/80d9dce016fd3d2a4a3e50e21a3f83cccefb9e69))
* **go:** Update image golang (205c763 → 5f1b98f) ([#453](https://github.com/maverickd650-labs/rss2discord/issues/453)) ([4352e96](https://github.com/maverickd650-labs/rss2discord/commit/4352e96566260828407d5b2d8b1165fe2c4c0419))


### Continuous Integration

* **github-action:** Update action actions/create-github-app-token (v3.3.0 → v3.4.0) ([#445](https://github.com/maverickd650-labs/rss2discord/issues/445)) ([8a116b8](https://github.com/maverickd650-labs/rss2discord/commit/8a116b80761e4425305c4a85bf5b0207ace14d81))
* **github-action:** Update action actions/dependency-review-action (v5.0.0 → v5.0.1) ([#441](https://github.com/maverickd650-labs/rss2discord/issues/441)) ([73024d9](https://github.com/maverickd650-labs/rss2discord/commit/73024d9bb5778eecfc8aad3ee023198386f84690))
* **github-action:** Update action anchore/sbom-action (v0.24.3 → v0.24.4) ([#452](https://github.com/maverickd650-labs/rss2discord/issues/452)) ([cdc025a](https://github.com/maverickd650-labs/rss2discord/commit/cdc025abb3cbf3cf9f2a964bcbe2870d8eea4e42))
* **github-action:** Update action github/codeql-action (v4.39.3 → v4.39.4) ([#449](https://github.com/maverickd650-labs/rss2discord/issues/449)) ([fef9794](https://github.com/maverickd650-labs/rss2discord/commit/fef979448e2590f433c6ffa67040240dfac261b4))
* **github-action:** Update action github/codeql-action (v4.39.4 → v4.39.5) ([#458](https://github.com/maverickd650-labs/rss2discord/issues/458)) ([e0857be](https://github.com/maverickd650-labs/rss2discord/commit/e0857be2568df023cba400eff86b626646120c8b))
* **github-action:** Update action jdx/mise-action (v5.2.10 → v5.3.0) ([#450](https://github.com/maverickd650-labs/rss2discord/issues/450)) ([6feedb1](https://github.com/maverickd650-labs/rss2discord/commit/6feedb13c0b824fa8c0fd47036d6b16ab3006820))
* **github-action:** Update action jdx/mise-action (v5.2.8 → v5.2.9) ([#444](https://github.com/maverickd650-labs/rss2discord/issues/444)) ([7c8cc62](https://github.com/maverickd650-labs/rss2discord/commit/7c8cc6298a11bae34a606e9ff7e492055c24032f))
* **github-action:** Update action jdx/mise-action (v5.2.9 → v5.2.10) ([#447](https://github.com/maverickd650-labs/rss2discord/issues/447)) ([0f55808](https://github.com/maverickd650-labs/rss2discord/commit/0f5580884fd4f76651a989707faaca1c073aa1d7))
* **github-action:** Update action ossf/scorecard-action (v2.5.0 → v2.6.0) ([#448](https://github.com/maverickd650-labs/rss2discord/issues/448)) ([ccef556](https://github.com/maverickd650-labs/rss2discord/commit/ccef5562788b174f3e499aaf08cbd0b6b7a89a5c))


### Miscellaneous Chores

* **config:** migrate config .renovaterc.json5 ([#439](https://github.com/maverickd650-labs/rss2discord/issues/439)) ([8569d44](https://github.com/maverickd650-labs/rss2discord/commit/8569d44d82926790c7d34c0f660c64995c8b6e2d))
* **deps:** Update kubernetes monorepo (v0.37.2 → v0.37.3) ([#457](https://github.com/maverickd650-labs/rss2discord/issues/457)) ([9ba83a5](https://github.com/maverickd650-labs/rss2discord/commit/9ba83a5da5551904212220ba16b118edb652e3e5))
* **deps:** Update module golang.org/x/tools (v0.52.0 → v0.53.0) ([#443](https://github.com/maverickd650-labs/rss2discord/issues/443)) ([898c936](https://github.com/maverickd650-labs/rss2discord/commit/898c9364985d9fe55504c4eb21d7ffa9984772be))
* **deps:** Update module sigs.k8s.io/controller-runtime (v0.25.2 → v0.25.3) ([#446](https://github.com/maverickd650-labs/rss2discord/issues/446)) ([a163865](https://github.com/maverickd650-labs/rss2discord/commit/a163865c1bc2fa60040cab5e7c7a903c170d0ac5))
* **github-release:** Update release cosign (3.1.4 → 3.1.5) ([#454](https://github.com/maverickd650-labs/rss2discord/issues/454)) ([5ed802c](https://github.com/maverickd650-labs/rss2discord/commit/5ed802cc15c31403bb2958a96993c2e6f677a64b))
* **github-release:** Update release cosign (3.1.5 → 3.1.6) ([#456](https://github.com/maverickd650-labs/rss2discord/issues/456)) ([14f67c5](https://github.com/maverickd650-labs/rss2discord/commit/14f67c5eb13e7e809424014344e70bcdbe6109a6))

## [0.19.1](https://github.com/maverickd650-labs/rss2discord/compare/v0.19.0...v0.19.1) (2026-11-17)


### Bug Fixes

* **container:** update image gcr.io/distroless/static (25ac8f0 → aafe993) ([#432](https://github.com/maverickd650-labs/rss2discord/issues/432)) ([4685504](https://github.com/maverickd650-labs/rss2discord/commit/468550431dc28426c4c8e1b22d6164cbf3f241df))
* **deps:** update dependency setup-envtest (0.25.2 → 0.25.3) ([#436](https://github.com/maverickd650-labs/rss2discord/issues/436)) ([3fe3930](https://github.com/maverickd650-labs/rss2discord/commit/3fe393014394fb8592ffc6f9fea9103f4382d3c7))
* **go:** Update Go toolchain ([#429](https://github.com/maverickd650-labs/rss2discord/issues/429)) ([fa250fa](https://github.com/maverickd650-labs/rss2discord/commit/fa250fadc53c4ea3ce9a5ea15dd2940b4d0e58fd))
* **go:** Update image golang (01aa404 → ec47ea3) ([#431](https://github.com/maverickd650-labs/rss2discord/issues/431)) ([1e8fa89](https://github.com/maverickd650-labs/rss2discord/commit/1e8fa89a54bf69113482b6f207dc9b5051c109dc))
* **go:** Update image golang (ec47ea3 → fe517ac) ([#435](https://github.com/maverickd650-labs/rss2discord/issues/435)) ([eff48a9](https://github.com/maverickd650-labs/rss2discord/commit/eff48a971dd25586587faf6a7895b90463721c4b))
* **go:** Update image golang (fe517ac → 205c763) ([#437](https://github.com/maverickd650-labs/rss2discord/issues/437)) ([4db1692](https://github.com/maverickd650-labs/rss2discord/commit/4db1692f363f569699fbca440d5f6dc124c76989))


### Continuous Integration

* **github-action:** Update action actions/setup-go (v7.0.0 → v7.1.0) ([#438](https://github.com/maverickd650-labs/rss2discord/issues/438)) ([4bb4049](https://github.com/maverickd650-labs/rss2discord/commit/4bb4049e9ef3360aadc0d39bc89cfaaf07412d3c))
* **github-action:** Update action jdx/mise-action (v5.2.7 → v5.2.8) ([#434](https://github.com/maverickd650-labs/rss2discord/issues/434)) ([4703c09](https://github.com/maverickd650-labs/rss2discord/commit/4703c0996c76a7b3a72390f7bac208325f4f73d7))


### Miscellaneous Chores

* **github-release:** Update release helm (4.3.1 → 4.3.2) ([#433](https://github.com/maverickd650-labs/rss2discord/issues/433)) ([c57c163](https://github.com/maverickd650-labs/rss2discord/commit/c57c16310c8e3a42ca0fa613ae2282a6b6c51eca))

## [0.19.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.18.0...v0.19.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* upgrading directly from a release that predates namespace-aware Atom parsing no longer carries stored entry identities over; affected Atom entries whose identity differed may be re-sent once.

### Bug Fixes

* architecture review follow-ups (shutdown-safe status, shim retirement, charset fallback, build fixes) ([#428](https://github.com/maverickd650-labs/rss2discord/issues/428)) ([92805ee](https://github.com/maverickd650-labs/rss2discord/commit/92805eedda8b0f05a0dab3864cc9ce796bb96be8))


### Code Refactoring

* **controller:** decompose previous identity migration tests ([#424](https://github.com/maverickd650-labs/rss2discord/issues/424)) ([db23730](https://github.com/maverickd650-labs/rss2discord/commit/db23730cdb9d9cb1be7fc2f2dfa76b04b4588f27))
* **controller:** reduce complexity of stripHTML and hasEndTagAt ([#422](https://github.com/maverickd650-labs/rss2discord/issues/422)) ([ae006a3](https://github.com/maverickd650-labs/rss2discord/commit/ae006a3fe900982137d40ae3ecb055c2f6bac0ca))
* **controller:** split render.go builders to reduce complexity ([#419](https://github.com/maverickd650-labs/rss2discord/issues/419)) ([971516e](https://github.com/maverickd650-labs/rss2discord/commit/971516eef4debeb299de10c7f3659f6a33d3dea1))
* **controller:** split TestSummarizeGroup into focused helpers ([#426](https://github.com/maverickd650-labs/rss2discord/issues/426)) ([e51f963](https://github.com/maverickd650-labs/rss2discord/commit/e51f9636a0e5cd005ead8f21eac25b79ed77aa19))
* **discord:** reduce complexity of webhook URL tests ([#420](https://github.com/maverickd650-labs/rss2discord/issues/420)) ([928fd3e](https://github.com/maverickd650-labs/rss2discord/commit/928fd3e90bca2e6cce73b9724d59d757793b2fb7))
* **discord:** split and simplify payload_test.go for code health ([#407](https://github.com/maverickd650-labs/rss2discord/issues/407)) ([9e7ee3e](https://github.com/maverickd650-labs/rss2discord/commit/9e7ee3ef2729d641048adf6ab9e3c664679082da))
* **discord:** split client_test.go into cohesive test files ([#418](https://github.com/maverickd650-labs/rss2discord/issues/418)) ([f641632](https://github.com/maverickd650-labs/rss2discord/commit/f641632736a00b99fe3fda3746200d6a4ce09391))
* **msgtemplate:** split checkNode into per-node helpers ([#414](https://github.com/maverickd650-labs/rss2discord/issues/414)) ([6af80a7](https://github.com/maverickd650-labs/rss2discord/commit/6af80a751b30933e5406941110d06d308efd996b))
* **rss:** simplify atom link retention, identity input and item decoding ([#423](https://github.com/maverickd650-labs/rss2discord/issues/423)) ([9cdc742](https://github.com/maverickd650-labs/rss2discord/commit/9cdc742ecebaab8df0399f38b4e6541d113d6c16))
* **test:** split and simplify the reason-constant guard tests ([#415](https://github.com/maverickd650-labs/rss2discord/issues/415)) ([ea5181f](https://github.com/maverickd650-labs/rss2discord/commit/ea5181fcfb11fefdd458a38c3ed64da15228dbad))


### Tests

* **controller:** reduce complexity and duplication in ports_test ([#421](https://github.com/maverickd650-labs/rss2discord/issues/421)) ([036f80c](https://github.com/maverickd650-labs/rss2discord/commit/036f80cb61cfa729ea2dfc380b441e33e474fdb7))
* **controller:** reduce complexity in backoff tests ([#425](https://github.com/maverickd650-labs/rss2discord/issues/425)) ([75deae2](https://github.com/maverickd650-labs/rss2discord/commit/75deae28f3e0ac03fde122ab6982c646f59d356d))
* **controller:** split processfeed_test.go into cohesive files ([#406](https://github.com/maverickd650-labs/rss2discord/issues/406)) ([e26de89](https://github.com/maverickd650-labs/rss2discord/commit/e26de89d9ffa8057a4001c3bf29b8bcf24ff252a))
* **controller:** split render tests by responsibility and table-drive them ([#416](https://github.com/maverickd650-labs/rss2discord/issues/416)) ([4093122](https://github.com/maverickd650-labs/rss2discord/commit/4093122702b38a0d53e68e6a149d47db143798b9))
* **controller:** split status store tests by responsibility and flatten them ([#417](https://github.com/maverickd650-labs/rss2discord/issues/417)) ([c2ff9c7](https://github.com/maverickd650-labs/rss2discord/commit/c2ff9c7e49c774e9421dc82e196fda56d094b083))
* group FeedGroup name and secret in setUpFeedGroup ([#412](https://github.com/maverickd650-labs/rss2discord/issues/412)) ([47743a5](https://github.com/maverickd650-labs/rss2discord/commit/47743a5b6bed51537cba1a2d62bc09844650b742))
* **metrics:** split metrics_test.go into cohesive files and simplify complex tests ([#410](https://github.com/maverickd650-labs/rss2discord/issues/410)) ([b19130e](https://github.com/maverickd650-labs/rss2discord/commit/b19130e808b77ab3275559ef2034d4de8d738ef9))
* **msgtemplate:** reduce cyclomatic complexity of msgtemplate tests ([#413](https://github.com/maverickd650-labs/rss2discord/issues/413)) ([c3cacd6](https://github.com/maverickd650-labs/rss2discord/commit/c3cacd60f54f4d09116cbb74dddff5ad06cdc221))
* **rss:** split parse_test.go into cohesive test files ([#408](https://github.com/maverickd650-labs/rss2discord/issues/408)) ([ae0dae3](https://github.com/maverickd650-labs/rss2discord/commit/ae0dae3dd6b54f8c7adced1030828efc00128e03))


### Continuous Integration

* **github-action:** Update action github/codeql-action (v4.39.2 → v4.39.3) ([#403](https://github.com/maverickd650-labs/rss2discord/issues/403)) ([0ab45ad](https://github.com/maverickd650-labs/rss2discord/commit/0ab45ad730749def25ee702790098c7b8fae570c))
* **github-action:** Update action jdx/mise-action (v5.2.6 → v5.2.7) ([#427](https://github.com/maverickd650-labs/rss2discord/issues/427)) ([84a8adc](https://github.com/maverickd650-labs/rss2discord/commit/84a8adca69e14408928b1395711414a59b3adf0a))


### Miscellaneous Chores

* **ci:** build out release-please config ([#404](https://github.com/maverickd650-labs/rss2discord/issues/404)) ([8c696a1](https://github.com/maverickd650-labs/rss2discord/commit/8c696a1eea3de91365d17f7a39aa54503d90c069))

## [0.18.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.17.0...v0.18.0) (2026-11-06)


### ⚠ BREAKING CHANGES

* **api:** a cluster whose FeedGroup CRD still lists v1alpha1 in status.storedVersions can't take this CRD. Upgrade through 0.17.x and confirm storedVersions is [v1beta1] first.

### Features

* **api:** remove v1alpha1 and the v1alpha1 converter ([#401](https://github.com/maverickd650-labs/rss2discord/issues/401)) ([06ba327](https://github.com/maverickd650-labs/rss2discord/commit/06ba32792d5086027ac9531d511c8ded8640b021))

## [0.17.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.16.1...v0.17.0) (2026-11-06)


### Features

* **api,controller:** promote FeedGroup to v1beta1 ([#390](https://github.com/maverickd650-labs/rss2discord/issues/390)) ([16308ef](https://github.com/maverickd650-labs/rss2discord/commit/16308ef2a5b6c7c6b920e2b7192067d85235861b))
* **deps:** update dependency promtool (3.15.1 → 3.16.0) ([#396](https://github.com/maverickd650-labs/rss2discord/issues/396)) ([5ad8bc5](https://github.com/maverickd650-labs/rss2discord/commit/5ad8bc545e8a3d265481a11e9c88b21e74391bac))


### Bug Fixes

* **go:** Update image golang (0c050fe → e519d3b) ([#399](https://github.com/maverickd650-labs/rss2discord/issues/399)) ([1083882](https://github.com/maverickd650-labs/rss2discord/commit/10838824bd13056b9555866f218d4d35059d71e7))
* **go:** Update image golang (2920bb1 → c292963) ([#391](https://github.com/maverickd650-labs/rss2discord/issues/391)) ([192329d](https://github.com/maverickd650-labs/rss2discord/commit/192329d3b744cf6a13afdf30b60627d2407777ab))
* **go:** Update image golang (c292963 → 0c050fe) ([#394](https://github.com/maverickd650-labs/rss2discord/issues/394)) ([076130b](https://github.com/maverickd650-labs/rss2discord/commit/076130b5ca6a4f8c693ed44e1299d1136e2ae21e))

## [0.16.1](https://github.com/maverickd650-labs/rss2discord/compare/v0.16.0...v0.16.1) (2026-11-04)


### Bug Fixes

* **controller:** address review findings on retry phase capture ([#372](https://github.com/maverickd650-labs/rss2discord/issues/372)) ([3a46384](https://github.com/maverickd650-labs/rss2discord/commit/3a46384794617412379f8ec00e10ce1285a5540d))
* **controller:** consolidate webhook Secret and Discord client setup ([#375](https://github.com/maverickd650-labs/rss2discord/issues/375)) ([597956b](https://github.com/maverickd650-labs/rss2discord/commit/597956bcf282f80a9a707d01e83075398906e9e8))
* **controller:** gate condition events on semantic changes ([#377](https://github.com/maverickd650-labs/rss2discord/issues/377)) ([dafbd1f](https://github.com/maverickd650-labs/rss2discord/commit/dafbd1f3136aa04320330a81fb21389160b049ac))
* **controller:** make retryRun own its phase snapshot ([#371](https://github.com/maverickd650-labs/rss2discord/issues/371)) ([0ccc018](https://github.com/maverickd650-labs/rss2discord/commit/0ccc0187c1c1f08909f5fa98f8241caa7bf2f7ee))
* **controller:** prevent nested script/style tags leaking content ([#381](https://github.com/maverickd650-labs/rss2discord/issues/381)) ([97e51eb](https://github.com/maverickd650-labs/rss2discord/commit/97e51eb74f7a1a58d672dd069603601a6da80b70))

## [0.16.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.15.0...v0.16.0) (2026-11-01)


### ⚠ BREAKING CHANGES

* statuses with stateVersion 0 are no longer migrated. Upgrade through 0.14.x or 0.15.x first and confirm no feed is still on the old format (see the README upgrade section).

### Features

* remove support for pre-stateVersion-1 feed statuses ([#356](https://github.com/maverickd650-labs/rss2discord/issues/356)) ([d4c6982](https://github.com/maverickd650-labs/rss2discord/commit/d4c6982ece00c6b3ea003b284ce4fad90788a31f))

## [0.15.0](https://github.com/maverickd650-labs/rss2discord/compare/v0.14.0...v0.15.0) (2026-11-01)


### Features

* **controller:** back off permanent send failures immediately and retry them when the webhook Secret changes ([#316](https://github.com/maverickd650-labs/rss2discord/issues/316)) ([283eb4d](https://github.com/maverickd650-labs/rss2discord/commit/283eb4d4f497d213437ddc62d17a970c06e6f3db))


### Bug Fixes

* **container:** update image gcr.io/distroless/static (18f4cc2 → 25ac8f0) ([#352](https://github.com/maverickd650-labs/rss2discord/issues/352)) ([0889404](https://github.com/maverickd650-labs/rss2discord/commit/08894040292189866535b6effb448403765d5be1))
* **controller:** keep fetch and delivery failures in separate retry runs; don't skip on filtered-entry evidence ([#337](https://github.com/maverickd650-labs/rss2discord/issues/337)) ([b129d55](https://github.com/maverickd650-labs/rss2discord/commit/b129d557dea394600b9096681d3495ca4a5fa084))
* **controller:** never record a stripped LastSent key a sibling shares during identity migrations ([#330](https://github.com/maverickd650-labs/rss2discord/issues/330)) ([a018bb9](https://github.com/maverickd650-labs/rss2discord/commit/a018bb943679309a078ece139a4a0c4f87f26040))
* **controller:** persist a reconcile's progress when a feed panics mid-delivery ([#343](https://github.com/maverickd650-labs/rss2discord/issues/343)) ([1fbd29f](https://github.com/maverickd650-labs/rss2discord/commit/1fbd29fb7ba57d4d4d0e643d9075aaf51deb2ed8))
* **rss:** typed fetch errors; oversized bodies and invalid URLs back off as permanent ([#327](https://github.com/maverickd650-labs/rss2discord/issues/327)) ([cac0105](https://github.com/maverickd650-labs/rss2discord/commit/cac01056dd13f74f70fd9e44fc4898e25c44f313))
* update refs ([#348](https://github.com/maverickd650-labs/rss2discord/issues/348)) ([46706eb](https://github.com/maverickd650-labs/rss2discord/commit/46706ebdd6403cb710ba68611644d86161e17afc))

## [0.14.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.13.1...v0.14.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* implement remaining improvement-plan items (xhtml, CRD validation, template helpers, imageStyle, PTB/Canary webhooks, catchUpLimit 0, chart values, controller split) ([#302](https://github.com/maverickd650/rss2discord-operator/issues/302))

### Features

* expose Content, Image, FeedTitle and PublishedUnix to message templates ([#299](https://github.com/maverickd650/rss2discord-operator/issues/299)) ([7dffae9](https://github.com/maverickd650/rss2discord-operator/commit/7dffae9848d30fcbfb425129e6fc014a5e16266b))
* implement remaining improvement-plan items (xhtml, CRD validation, template helpers, imageStyle, PTB/Canary webhooks, catchUpLimit 0, chart values, controller split) ([#302](https://github.com/maverickd650/rss2discord-operator/issues/302)) ([0949001](https://github.com/maverickd650/rss2discord-operator/commit/094900144ba9c4520019a0f8ff11e4f1953c5790))
* **metrics:** per-feed health and freshness gauges with alerts that survive backoff ([#296](https://github.com/maverickd650/rss2discord-operator/issues/296)) ([5d94952](https://github.com/maverickd650/rss2discord-operator/commit/5d949521a1d41a0a1f433e55162fc2c06fdd4083))
* **rss:** read thumbnails and descriptions from media:group (YouTube feeds) ([#298](https://github.com/maverickd650/rss2discord-operator/issues/298)) ([614625f](https://github.com/maverickd650/rss2discord-operator/commit/614625f9e70180cf97f88fd732e4f91392cdda03))


### Bug Fixes

* bound message templates, filter links and cap Retry-After ([#308](https://github.com/maverickd650/rss2discord-operator/issues/308)) ([259393d](https://github.com/maverickd650/rss2discord-operator/commit/259393d62e112eebde4b936d9ad437c1c427745e))
* **container:** update image gcr.io/distroless/static (d620678 → 18f4cc2) ([#282](https://github.com/maverickd650/rss2discord-operator/issues/282)) ([bfe2944](https://github.com/maverickd650/rss2discord-operator/commit/bfe29443b1ccd16e03763367546ef11f0bd8e1a5))
* **controller:** classify blocked-address and TLS fetch failures as permanent ([#295](https://github.com/maverickd650/rss2discord-operator/issues/295)) ([e305881](https://github.com/maverickd650/rss2discord-operator/commit/e305881327bc19c08cf7ecb3848ef53c70bb8920))
* **controller:** omit timestamps for entries without a publish date ([#293](https://github.com/maverickd650/rss2discord-operator/issues/293)) ([9752495](https://github.com/maverickd650/rss2discord-operator/commit/9752495187fbeb381f3c4c71d294a72ef991c65b))
* **controller:** persist status when interval cannot be parsed ([#300](https://github.com/maverickd650/rss2discord-operator/issues/300)) ([e9f41ea](https://github.com/maverickd650/rss2discord-operator/commit/e9f41eab5d95f118e31b55d5392dd6446904b4ba))
* **deps:** update dependency kubectl (1.37.1 → 1.37.2) ([#289](https://github.com/maverickd650/rss2discord-operator/issues/289)) ([5fa794f](https://github.com/maverickd650/rss2discord-operator/commit/5fa794f7afa70e57d53a1f00693c9585debd6819))
* **go:** Update image golang (2669ec9 → 2920bb1) ([#303](https://github.com/maverickd650/rss2discord-operator/issues/303)) ([505f25b](https://github.com/maverickd650/rss2discord-operator/commit/505f25ba8b9cf8ded2c535f98dd3ae2eb3d447d6))
* **go:** Update image golang (6f1acc8 → b760209) ([#290](https://github.com/maverickd650/rss2discord-operator/issues/290)) ([65c48cf](https://github.com/maverickd650/rss2discord-operator/commit/65c48cfe4de5f4bc097aeff2b8bc8282f046ef5b))
* **go:** Update image golang (b760209 → 2669ec9) ([#291](https://github.com/maverickd650/rss2discord-operator/issues/291)) ([0626bcb](https://github.com/maverickd650/rss2discord-operator/commit/0626bcb890ca429e77d1b931c585b85c5d17e429))
* **go:** Update image golang (f20d83a → 6f1acc8) ([#286](https://github.com/maverickd650/rss2discord-operator/issues/286)) ([22d9315](https://github.com/maverickd650/rss2discord-operator/commit/22d9315954ac3cf4cb1bfc2ee2ea09fa4973213a))
* keep the ambiguous legacy catch-up cap across a failed first send ([#310](https://github.com/maverickd650/rss2discord-operator/issues/310)) ([133972f](https://github.com/maverickd650/rss2discord-operator/commit/133972f6b558b483aea05342a30c5a78780125eb))
* migrate legacy feed identities and settle pre-initialized statuses ([#305](https://github.com/maverickd650/rss2discord-operator/issues/305)) ([3f46c5c](https://github.com/maverickd650/rss2discord-operator/commit/3f46c5c5594281d1776975b5d2ca2dbbc1657f8b))
* namespace-aware Atom parsing with identity migration, bounded rate-limit cooldowns, clamped webhook error ([#313](https://github.com/maverickd650/rss2discord-operator/issues/313)) ([fb50353](https://github.com/maverickd650/rss2discord-operator/commit/fb503531101fe4f85bd2fc0ef5f0924055ef4790))
* **rss:** bound decoded item, link, media and category counts ([#304](https://github.com/maverickd650/rss2discord-operator/issues/304)) ([e45e0a1](https://github.com/maverickd650/rss2discord-operator/commit/e45e0a104aa706dc29fbbb8a430a6182daa67343))
* **rss:** stop namespaced extension elements overriding core RSS fields ([#297](https://github.com/maverickd650/rss2discord-operator/issues/297)) ([fc49dea](https://github.com/maverickd650/rss2discord-operator/commit/fc49deaa2448a49440d2f2c29b28502042b3fadf))
* stop the skip probe double-counting overflow; make feedRenderer own its preparation ([#309](https://github.com/maverickd650/rss2discord-operator/issues/309)) ([044a9c4](https://github.com/maverickd650/rss2discord-operator/commit/044a9c46e042bc2cd95027a00f64b2fe5198224a))

## [0.13.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.13.0...v0.13.1) (2026-10-23)


### Bug Fixes

* **container:** update image gcr.io/distroless/static (5167571 → d620678) ([#277](https://github.com/maverickd650/rss2discord-operator/issues/277)) ([fc766ff](https://github.com/maverickd650/rss2discord-operator/commit/fc766ff1c2999b02ddd846cee95ead2f3a217c03))
* **container:** update image gcr.io/distroless/static (e2e927e → 5167571) ([#272](https://github.com/maverickd650/rss2discord-operator/issues/272)) ([fdd352b](https://github.com/maverickd650/rss2discord-operator/commit/fdd352b375c5a55aaf8ed93c15bdd72051df6789))
* **deps:** update dependency promtool (3.15.0 → 3.15.1) ([#279](https://github.com/maverickd650/rss2discord-operator/issues/279)) ([9776cbc](https://github.com/maverickd650/rss2discord-operator/commit/9776cbc2bf4b9e0bcfad6d004f9dfd8074c4bd99))
* **go:** Update Go toolchain ([#273](https://github.com/maverickd650/rss2discord-operator/issues/273)) ([a4c880a](https://github.com/maverickd650/rss2discord-operator/commit/a4c880aac104879779d5a18219592ed682e86210))
* **go:** Update image golang (9578611 → f241642) ([#276](https://github.com/maverickd650/rss2discord-operator/issues/276)) ([53b7152](https://github.com/maverickd650/rss2discord-operator/commit/53b7152906b798f62f4925b18d9d12f58eac3cb4))
* **go:** Update image golang (f241642 → f20d83a) ([#278](https://github.com/maverickd650/rss2discord-operator/issues/278)) ([74c6c67](https://github.com/maverickd650/rss2discord-operator/commit/74c6c678a351e842501fa5f7a1e1eff1acb6ec0d))

## [0.13.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.12.2...v0.13.0) (2026-10-17)


### Features

* **deps:** update module go:sigs.k8s.io/controller-tools/cmd/controller-gen (0.22.0 → v0.23.0) ([#267](https://github.com/maverickd650/rss2discord-operator/issues/267)) ([100abbb](https://github.com/maverickd650/rss2discord-operator/commit/100abbbe2fbb3ba6e3064355274cf628c8ad4013))
* **deps:** update module sigs.k8s.io/logtools (v0.10.1 → v0.11.0) ([#269](https://github.com/maverickd650/rss2discord-operator/issues/269)) ([8375eaf](https://github.com/maverickd650/rss2discord-operator/commit/8375eaf181ed81a0c680ed229a6b95c78b1978fd))


### Bug Fixes

* **go:** Update image golang (007a316 → 8201530) ([#265](https://github.com/maverickd650/rss2discord-operator/issues/265)) ([9f40563](https://github.com/maverickd650/rss2discord-operator/commit/9f405632bfb4f912f8c8218eb0c7efae5cdb024b))
* **go:** Update image golang (e432b43 → 007a316) ([#263](https://github.com/maverickd650/rss2discord-operator/issues/263)) ([35966b1](https://github.com/maverickd650/rss2discord-operator/commit/35966b1502aeb0d68e37a359b8b8033464db7327))

## [0.12.2](https://github.com/maverickd650/rss2discord-operator/compare/v0.12.1...v0.12.2) (2026-10-10)


### Bug Fixes

* fix vulernability in cel ([#249](https://github.com/maverickd650/rss2discord-operator/issues/249)) ([05418bd](https://github.com/maverickd650/rss2discord-operator/commit/05418bd7cf10c0d5066cb1182ffe0009bcc7ffd6))
* redo strip html ([#251](https://github.com/maverickd650/rss2discord-operator/issues/251)) ([08977d4](https://github.com/maverickd650/rss2discord-operator/commit/08977d4442e3c6bcf672070a769759a2528ef785))
* stop self-triggered reconcile loop, cap permanent backoff, pace Discord sends, bound status size ([#258](https://github.com/maverickd650/rss2discord-operator/issues/258)) ([0ab03b2](https://github.com/maverickd650/rss2discord-operator/commit/0ab03b242710c49b951468e75423af1b0146952d))
* stop webhook token leaking via parse errors; harden span redaction ([#257](https://github.com/maverickd650/rss2discord-operator/issues/257)) ([37fda3f](https://github.com/maverickd650/rss2discord-operator/commit/37fda3fb6a6ac78e6ac77bd35707d7e0c1bfba21))


### Performance Improvements

* **rss:** avoid failed time.Parse attempts in parseTime ([#252](https://github.com/maverickd650/rss2discord-operator/issues/252)) ([5f63b56](https://github.com/maverickd650/rss2discord-operator/commit/5f63b56287b6a41efe626989493b60eb961a52e2))

## [0.12.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.12.0...v0.12.1) (2026-10-09)


### Bug Fixes

* **go:** Update Go toolchain ([#246](https://github.com/maverickd650/rss2discord-operator/issues/246)) ([d75a857](https://github.com/maverickd650/rss2discord-operator/commit/d75a85754446962d9a957f89619e458e4340f16a))
* **go:** Update image golang (1e93e00 → 162be52) ([#242](https://github.com/maverickd650/rss2discord-operator/issues/242)) ([bd7ffc9](https://github.com/maverickd650/rss2discord-operator/commit/bd7ffc9765a2f0288ac1974e915ecea820b3766d))

## [0.12.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.11.2...v0.12.0) (2026-10-06)


### Features

* **container:** update image golang (1.26 → 1.27) ([#194](https://github.com/maverickd650/rss2discord-operator/issues/194)) ([8adee4d](https://github.com/maverickd650/rss2discord-operator/commit/8adee4d78ca391f748073860e8ec61201c0137b7))
* **deps:** update dependency golangci-lint (2.12.2 → 2.13.1) ([#195](https://github.com/maverickd650/rss2discord-operator/issues/195)) ([8450ad9](https://github.com/maverickd650/rss2discord-operator/commit/8450ad979b879ac26cf5cb23883e25a191bcb9b6))
* **deps:** update dependency golangci-lint (2.13.1 → 2.14.0) ([#202](https://github.com/maverickd650/rss2discord-operator/issues/202)) ([0a31949](https://github.com/maverickd650/rss2discord-operator/commit/0a31949ed7350945d602225628bcad1be2867319))
* **deps:** update dependency kubebuilder (4.15.0 → 4.16.0) ([#222](https://github.com/maverickd650/rss2discord-operator/issues/222)) ([4f95c22](https://github.com/maverickd650/rss2discord-operator/commit/4f95c22618df3e54f88d3ae7d00dbc70cf0194f0))
* **deps:** update dependency kubectl (1.36.2 → 1.37.0) ([#166](https://github.com/maverickd650/rss2discord-operator/issues/166)) ([d0909db](https://github.com/maverickd650/rss2discord-operator/commit/d0909dbc6e4520801987c81b4ea2a09275f9ce31))
* **deps:** update dependency promtool (3.13.1 → 3.14.0) ([#178](https://github.com/maverickd650/rss2discord-operator/issues/178)) ([f10fef8](https://github.com/maverickd650/rss2discord-operator/commit/f10fef8c1908aee2767ade04eb11c891ab07d166))
* **deps:** update dependency promtool (3.14.0 → 3.15.0) ([#224](https://github.com/maverickd650/rss2discord-operator/issues/224)) ([99a3ca1](https://github.com/maverickd650/rss2discord-operator/commit/99a3ca16955add30e21a70567e07ca5947f53ced))
* **deps:** update dependency setup-envtest (0.24.1 → 0.25.2) ([#211](https://github.com/maverickd650/rss2discord-operator/issues/211)) ([052fc9d](https://github.com/maverickd650/rss2discord-operator/commit/052fc9d7097c0a11cee0f7977d6f832f84d1100a))
* upgrade kubebuilder scaffold to v4.16.0 ([#236](https://github.com/maverickd650/rss2discord-operator/issues/236)) ([1046cbd](https://github.com/maverickd650/rss2discord-operator/commit/1046cbdd8e96370596c813d83db7d53d62713d6c))


### Bug Fixes

* build with Go 1.27.1 and write status via generated SSA apply configurations ([#237](https://github.com/maverickd650/rss2discord-operator/issues/237)) ([ab467ec](https://github.com/maverickd650/rss2discord-operator/commit/ab467ec897e418fc8e1c393f70218274d2398ca1))
* **container:** update image gcr.io/distroless/static (1c2c046 → e2e927e) ([#212](https://github.com/maverickd650/rss2discord-operator/issues/212)) ([469546e](https://github.com/maverickd650/rss2discord-operator/commit/469546e67cf9193d2c13baf80d5efa6375f1662e))
* **container:** update image gcr.io/distroless/static (d29e660 → f7f8f72) ([#157](https://github.com/maverickd650/rss2discord-operator/issues/157)) ([f0f1a3d](https://github.com/maverickd650/rss2discord-operator/commit/f0f1a3d9f383463db9c3479ecf33c37939a8f4ee))
* **container:** update image gcr.io/distroless/static (f7f8f72 → 1c2c046) ([#196](https://github.com/maverickd650/rss2discord-operator/issues/196)) ([c9d4f03](https://github.com/maverickd650/rss2discord-operator/commit/c9d4f036204f1c46399f646ca85054480ebcb78e))
* **container:** update image golang (079e598 → d52df9c) ([#156](https://github.com/maverickd650/rss2discord-operator/issues/156)) ([902a1b3](https://github.com/maverickd650/rss2discord-operator/commit/902a1b37b6d7cab6880b3579f9855438b3ea45e5))
* **container:** update image golang (0ecdc2a → 23fe807) ([#207](https://github.com/maverickd650/rss2discord-operator/issues/207)) ([85e8de9](https://github.com/maverickd650/rss2discord-operator/commit/85e8de94e4881c7747d0c879f1019e43c0ba81be))
* **container:** update image golang (23fe807 → 1e93e00) ([#235](https://github.com/maverickd650/rss2discord-operator/issues/235)) ([3e19629](https://github.com/maverickd650/rss2discord-operator/commit/3e196293082ab14e4c15e99c6e385539bbc9e95f))
* **container:** update image golang (ae5a231 → 3aff665) ([#163](https://github.com/maverickd650/rss2discord-operator/issues/163)) ([2976114](https://github.com/maverickd650/rss2discord-operator/commit/2976114e333bb7521ca00833184a5ee73160f70b))
* **container:** update image golang (d52df9c → ae5a231) ([#158](https://github.com/maverickd650/rss2discord-operator/issues/158)) ([2960d34](https://github.com/maverickd650/rss2discord-operator/commit/2960d343f944384143aa9fa256780c9483b6026f))
* **deps:** update dependency kubectl (1.37.0 → 1.37.1) ([#223](https://github.com/maverickd650/rss2discord-operator/issues/223)) ([cc75e15](https://github.com/maverickd650/rss2discord-operator/commit/cc75e15a6a95a4b71a5744a0457959efa19572cf))
* **deps:** update dependency promtool (3.13.0 → 3.13.1) ([#152](https://github.com/maverickd650/rss2discord-operator/issues/152)) ([a7ce8a2](https://github.com/maverickd650/rss2discord-operator/commit/a7ce8a2b3d81d6c0f9b3f8e7f836c3c26ac9a651))
* **rss:** enforce SSRF guard at connect time and harden transport ([#240](https://github.com/maverickd650/rss2discord-operator/issues/240)) ([4089031](https://github.com/maverickd650/rss2discord-operator/commit/40890315c7e893243ede41142b0a7611746fdf90))


### Performance Improvements

* set GOMEMLIMIT, cache-friendly image build, prune removed feed metrics ([#241](https://github.com/maverickd650/rss2discord-operator/issues/241)) ([19b5ae3](https://github.com/maverickd650/rss2discord-operator/commit/19b5ae307365eba34ebe4eddb22a54463a01bd7d))

## [0.11.2](https://github.com/maverickd650/rss2discord-operator/compare/v0.11.1...v0.11.2) (2026-07-09)


### Bug Fixes

* **container:** update image gcr.io/distroless/static (963fa6c → d29e660) ([#146](https://github.com/maverickd650/rss2discord-operator/issues/146)) ([2733cda](https://github.com/maverickd650/rss2discord-operator/commit/2733cda584e4cc3ae72cd97b9d24e9c357237eaf))
* **container:** update image golang (b900de9 → 079e598) ([#147](https://github.com/maverickd650/rss2discord-operator/issues/147)) ([25ca43b](https://github.com/maverickd650/rss2discord-operator/commit/25ca43b132aa5a8da8ce089ebc966b8bedc96f52))

## [0.11.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.11.0...v0.11.1) (2026-07-08)


### Bug Fixes

* **container:** update image golang (f96cc55 → b900de9) ([#141](https://github.com/maverickd650/rss2discord-operator/issues/141)) ([dadc408](https://github.com/maverickd650/rss2discord-operator/commit/dadc408b62116f758d3f578cb4e48e603300ac47))
* **deps:** update dependency go (1.26.4 → 1.26.5) ([#142](https://github.com/maverickd650/rss2discord-operator/issues/142)) ([5a27be2](https://github.com/maverickd650/rss2discord-operator/commit/5a27be25f2a35168299ef774bfcefb386efe3722))

## [0.11.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.10.1...v0.11.0) (2026-07-03)


### Features

* add optional OTel tracing on outbound RSS/Discord HTTP ([#115](https://github.com/maverickd650/rss2discord-operator/issues/115)) ([2f47a64](https://github.com/maverickd650/rss2discord-operator/commit/2f47a640e6655d52cd08dc85d0c809984cdb1868))
* **controller:** add requeue jitter and pin the priority queue ([#110](https://github.com/maverickd650/rss2discord-operator/issues/110)) ([607bb4f](https://github.com/maverickd650/rss2discord-operator/commit/607bb4f37f31917e5073c81439b3b07f4cd24c3c))
* **controller:** migrate status writes to server-side apply ([#112](https://github.com/maverickd650/rss2discord-operator/issues/112)) ([5e21247](https://github.com/maverickd650/rss2discord-operator/commit/5e212478846f708e6c7e859991d456a04b7e6000))
* **discord:** share a process-wide rate limiter across webhook clients ([#109](https://github.com/maverickd650/rss2discord-operator/issues/109)) ([8d8683b](https://github.com/maverickd650/rss2discord-operator/commit/8d8683be2033b0dd1e6f5cf15de98abcab974245))
* **rss:** support RSS 1.0 (RDF) feeds and classify unrecognized formats ([#107](https://github.com/maverickd650/rss2discord-operator/issues/107)) ([71ebbef](https://github.com/maverickd650/rss2discord-operator/commit/71ebbef3dc246f60589f331af29dcf78ba853da6))


### Bug Fixes

* clean up resurrected test-chart.yml in helm-chart-refresh ([#134](https://github.com/maverickd650/rss2discord-operator/issues/134)) ([7dacbd4](https://github.com/maverickd650/rss2discord-operator/commit/7dacbd46882c3c50bc1f9a5032f70117ce481fc5))
* **devcontainer:** install mise from a pinned release binary, not curl|sh ([#118](https://github.com/maverickd650/rss2discord-operator/issues/118)) ([cf23976](https://github.com/maverickd650/rss2discord-operator/commit/cf23976be346a9a112e439c166ee6e890de849c5))
* sync dist/install.yaml with the current CRD ([#130](https://github.com/maverickd650/rss2discord-operator/issues/130)) ([2b1773d](https://github.com/maverickd650/rss2discord-operator/commit/2b1773dbdeeb452650a2104a170fc857ddb6d6b0))

## [0.10.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.10.0...v0.10.1) (2026-07-01)


### Bug Fixes

* harden reconcile interval, SSRF guard, and Discord redirects ([#99](https://github.com/maverickd650/rss2discord-operator/issues/99)) ([a6ffec3](https://github.com/maverickd650/rss2discord-operator/commit/a6ffec36e3f695a7801fc385ee4d1e080a02d452))

## [0.10.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.9.1...v0.10.0) (2026-06-27)


### Features

* **api:** harden FeedGroup CRD validation and field types ([#93](https://github.com/maverickd650/rss2discord-operator/issues/93)) ([605ed9e](https://github.com/maverickd650/rss2discord-operator/commit/605ed9ee85ad96bff8a7f5993b5d8bd1958c0d1f))

## [0.9.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.9.0...v0.9.1) (2026-06-27)


### Bug Fixes

* **deps:** bump go.opentelemetry.io/otel/sdk to v1.44.0 ([#85](https://github.com/maverickd650/rss2discord-operator/issues/85)) ([e86dbdf](https://github.com/maverickd650/rss2discord-operator/commit/e86dbdf74b3d6ca4cb233348daad286876b28bea))
* **rss:** close NAT64 (RFC 6052) SSRF guard bypass in isPublicIP ([#90](https://github.com/maverickd650/rss2discord-operator/issues/90)) ([868833c](https://github.com/maverickd650/rss2discord-operator/commit/868833ce38f668caf2fbe79e76dd7d07f6c1ad66))

## [0.9.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.8.0...v0.9.0) (2026-06-26)


### Features

* add mise task to refresh dist/chart from config/ without clobbering hand edits ([#81](https://github.com/maverickd650/rss2discord-operator/issues/81)) ([38c4c88](https://github.com/maverickd650/rss2discord-operator/commit/38c4c888956eb32b3257643059cd1f28b20ef70a))
* identify the failing feed and reason in fetch/send-error alerts ([#83](https://github.com/maverickd650/rss2discord-operator/issues/83)) ([b8ada6c](https://github.com/maverickd650/rss2discord-operator/commit/b8ada6c61c1d8c9b5b5de1aefc168ef640d08fc1))

## [0.8.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.7.0...v0.8.0) (2026-06-26)


### ⚠ BREAKING CHANGES

* a feed entry that permanently fails to send (e.g. Discord 400s on that entry's specific content) now blocks every later entry in the same feed until it's resolved or the FeedGroup spec changes, instead of being silently dropped while the rest of the feed kept flowing. This trades head-of-line blocking for no-silent-data-loss, which we consider the correct default for an at-least-once delivery system, but it is an observable behavior change worth a release note.

### Bug Fixes

* redact webhook secrets from errors, clear stale failure state on recovery ([#79](https://github.com/maverickd650/rss2discord-operator/issues/79)) ([5be7d6b](https://github.com/maverickd650/rss2discord-operator/commit/5be7d6bb1f3dcd0682dccfbc1f045e0e6e1dd6ba))
* stop a failed feed entry from being silently dropped or stranded ([#77](https://github.com/maverickd650/rss2discord-operator/issues/77)) ([2fed502](https://github.com/maverickd650/rss2discord-operator/commit/2fed50298c358c9efa9401d1da2321122a7ff64a))

## [0.7.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.6.3...v0.7.0) (2026-06-25)


### ⚠ BREAKING CHANGES

* rss2discord_feed_request_duration_seconds and rss2discord_message_overflow_chars no longer expose classic _bucket series. Any external dashboard, recording rule, or alert querying ..._bucket/le on these two metrics will stop matching. Scraping with prometheus.scrapeNativeHistograms=false (or an older Prometheus without native histogram support) now yields _count/_sum only, with no histogram_quantile resolution -- there is no classic fallback. The bundled dashboard and PrometheusRule have been updated accordingly.
* FeedGroupStatus's per-feed-URL maps (lastChecked, lastSeenEntry, lastSent, lastError, feedETag, feedLastModified, retryCount) are replaced by status.feeds[], keyed by rssUrl. Status is server-generated, so existing FeedGroups get fresh status on their next reconcile with no manual migration -- but anything scripting against the old shape (e.g. `kubectl get feedgroup -o jsonpath='{.status.lastError}'`) needs to read .status.feeds[].lastError instead.
* **container:** Update image ghcr.io/devcontainers/features/docker-in-docker (3 → 4) ([#70](https://github.com/maverickd650/rss2discord-operator/issues/70))

### Features

* add exponential backoff for permanent feed fetch failures ([#75](https://github.com/maverickd650/rss2discord-operator/issues/75)) ([fc3c804](https://github.com/maverickd650/rss2discord-operator/commit/fc3c8040cff366df295b0a1c3bdfcf2acf9d7e3d))
* classify feed failures, restructure status, and diversify metrics ([#73](https://github.com/maverickd650/rss2discord-operator/issues/73)) ([3a1fb6c](https://github.com/maverickd650/rss2discord-operator/commit/3a1fb6c292fd9a07a08dee81a9e85f5fd645b349))
* **container:** Update image ghcr.io/devcontainers/features/docker-in-docker (3 → 4) ([#70](https://github.com/maverickd650/rss2discord-operator/issues/70)) ([68a998d](https://github.com/maverickd650/rss2discord-operator/commit/68a998d852fd950cd1012cecc429fe247f33f670))
* export histograms native-only and add reconcile duration metric ([#76](https://github.com/maverickd650/rss2discord-operator/issues/76)) ([b370386](https://github.com/maverickd650/rss2discord-operator/commit/b3703862bfd5522424e41736f342e2f3dbc94015))

## [0.6.3](https://github.com/maverickd650/rss2discord-operator/compare/v0.6.2...v0.6.3) (2026-06-24)


### Bug Fixes

* add capabilities ([#65](https://github.com/maverickd650/rss2discord-operator/issues/65)) ([e369b02](https://github.com/maverickd650/rss2discord-operator/commit/e369b0204e8819720b027e71cc80f209d7b7448c))

## [0.6.2](https://github.com/maverickd650/rss2discord-operator/compare/v0.6.1...v0.6.2) (2026-06-23)


### Bug Fixes

* freshness tracks last successful check, not last delivery ([#63](https://github.com/maverickd650/rss2discord-operator/issues/63)) ([f03142f](https://github.com/maverickd650/rss2discord-operator/commit/f03142fe80e270e2a65215e02ff5ceba997f4e1d))

## [0.6.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.6.0...v0.6.1) (2026-06-23)


### Bug Fixes

* **chart:** move ServiceMonitor native histogram fields to spec top level ([#61](https://github.com/maverickd650/rss2discord-operator/issues/61)) ([a8cb30b](https://github.com/maverickd650/rss2discord-operator/commit/a8cb30b18c4beed468c1d74648739dfab57b60f9))

## [0.6.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.5.0...v0.6.0) (2026-06-23)


### Features

* add Prometheus native histogram support for request latency ([#58](https://github.com/maverickd650/rss2discord-operator/issues/58)) ([dec2ffb](https://github.com/maverickd650/rss2discord-operator/commit/dec2ffb177ec7670e78d27a36897ba6834d7989d))
* redesign Grafana dashboard and ship it via grafana-operator ([#57](https://github.com/maverickd650/rss2discord-operator/issues/57)) ([a0e69c1](https://github.com/maverickd650/rss2discord-operator/commit/a0e69c10b1ef57505da29ec430a7619e96bb05ec))


### Bug Fixes

* increase test coverage ([#54](https://github.com/maverickd650/rss2discord-operator/issues/54)) ([c6c4cd0](https://github.com/maverickd650/rss2discord-operator/commit/c6c4cd03a692c84102b176338f37906d4c2780aa))

## [0.5.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.4.3...v0.5.0) (2026-06-23)


### Features

* add request latency and delivery freshness metrics ([#50](https://github.com/maverickd650/rss2discord-operator/issues/50)) ([503d475](https://github.com/maverickd650/rss2discord-operator/commit/503d47565617ede56bd3e2ffd85a3a2121578baa))


### Bug Fixes

* deliver newest entries for date-less feeds and harden rate-limit/status handling ([#48](https://github.com/maverickd650/rss2discord-operator/issues/48)) ([8adaa4f](https://github.com/maverickd650/rss2discord-operator/commit/8adaa4f967a18b11ac474246558a8e68d008f18b))

## [0.4.3](https://github.com/maverickd650/rss2discord-operator/compare/v0.4.2...v0.4.3) (2026-06-22)


### Bug Fixes

* flag the LastChecked 304 status-write fix for release-please ([#45](https://github.com/maverickd650/rss2discord-operator/issues/45)) ([cc3f1c2](https://github.com/maverickd650/rss2discord-operator/commit/cc3f1c219152b62e6625ada3dc1dc7d64a2cdd77))

## [0.4.2](https://github.com/maverickd650/rss2discord-operator/compare/v0.4.1...v0.4.2) (2026-06-21)


### Bug Fixes

* strip trailing "Continue reading" boilerplate, remove dead Embed.ImageURL ([#42](https://github.com/maverickd650/rss2discord-operator/issues/42)) ([04fc026](https://github.com/maverickd650/rss2discord-operator/commit/04fc0269b03fa8d284d5fcc15be8587578627ade))

## [0.4.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.4.0...v0.4.1) (2026-06-21)


### Bug Fixes

* fall back to catch-up when LastSeenEntry scrolls out of the feed window ([#38](https://github.com/maverickd650/rss2discord-operator/issues/38)) ([8af17de](https://github.com/maverickd650/rss2discord-operator/commit/8af17de3b212d54cf63b7c92adf3ef5306c58fec))
* handle non-UTF-8 feeds, link/title churn, relative Atom links, and HTML in titles ([#41](https://github.com/maverickd650/rss2discord-operator/issues/41)) ([d048fe9](https://github.com/maverickd650/rss2discord-operator/commit/d048fe96d2a281ea33ebb521ff41314cc1e6ff53))

## [0.4.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.3.0...v0.4.0) (2026-06-21)


### ⚠ BREAKING CHANGES

* **container:** Update image ghcr.io/devcontainers/features/docker-in-docker (2 → 3) ([#26](https://github.com/maverickd650/rss2discord-operator/issues/26))

### Features

* add fuzz test for feed parser, expose entry author/categories ([#34](https://github.com/maverickd650/rss2discord-operator/issues/34)) ([023ac5a](https://github.com/maverickd650/rss2discord-operator/commit/023ac5a5ad1b2281c9a310b3e18c915329610817))
* **chart:** add Grafana dashboard + PrometheusRule, shorten resource names ([#35](https://github.com/maverickd650/rss2discord-operator/issues/35)) ([f33fd1b](https://github.com/maverickd650/rss2discord-operator/commit/f33fd1b329ac9a33227396589933c20977be1aaa))
* **container:** Update image ghcr.io/devcontainers/features/docker-in-docker (2 → 3) ([#26](https://github.com/maverickd650/rss2discord-operator/issues/26)) ([492a51c](https://github.com/maverickd650/rss2discord-operator/commit/492a51cad1d7d36ddb17538fb75070e5f6bad714))


### Bug Fixes

* **chart:** add OCI source annotation so Renovate can find release notes ([#32](https://github.com/maverickd650/rss2discord-operator/issues/32)) ([b88fa0f](https://github.com/maverickd650/rss2discord-operator/commit/b88fa0f725c459c799ae4f3acf07c0923a733b02))
* **ci:** address zizmor findings in release workflow ([#30](https://github.com/maverickd650/rss2discord-operator/issues/30)) ([38f6f36](https://github.com/maverickd650/rss2discord-operator/commit/38f6f36279d219ea49795737dd3babc9872997cd))

## [0.3.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.2.2...v0.3.0) (2026-06-20)


### Features

* add per-outcome metrics and persistent-failure Events for feed processing ([#15](https://github.com/maverickd650/rss2discord-operator/issues/15)) ([dfbc96b](https://github.com/maverickd650/rss2discord-operator/commit/dfbc96b66fc143bfe125d148c8d001be4b1b59c3))
* skip re-fetching unchanged RSS feeds via conditional GET ([#13](https://github.com/maverickd650/rss2discord-operator/issues/13)) ([15bc767](https://github.com/maverickd650/rss2discord-operator/commit/15bc767398d28ce71ceb6731aaff58d8fbf155a7))
* support Discord embeds, forum channels, and webhook branding ([#12](https://github.com/maverickd650/rss2discord-operator/issues/12)) ([7f0438d](https://github.com/maverickd650/rss2discord-operator/commit/7f0438d1ed16f7afcbf0b50595afa5a409d1c499))


### Bug Fixes

* bound feed fan-out, tighten SSRF guard, sanitize embed URLs, stop infinite render retries ([#20](https://github.com/maverickd650/rss2discord-operator/issues/20)) ([0ebbd5b](https://github.com/maverickd650/rss2discord-operator/commit/0ebbd5b23275df06051f26f6566c62baa13dd809))
* cap initial backlog catch-up and strip HTML from Discord messages ([#10](https://github.com/maverickd650/rss2discord-operator/issues/10)) ([17bb2f5](https://github.com/maverickd650/rss2discord-operator/commit/17bb2f529a6e49c83ee49594b7a7d022904b783f))
* **chart:** restore Interval/RetryInterval validation in Helm CRD ([#22](https://github.com/maverickd650/rss2discord-operator/issues/22)) ([92934c1](https://github.com/maverickd650/rss2discord-operator/commit/92934c1e836f23c31806f6440aeffec52e67dcfa))
* prevent dropped entries from conditional GETs and prune stale feed status ([#14](https://github.com/maverickd650/rss2discord-operator/issues/14)) ([8e06824](https://github.com/maverickd650/rss2discord-operator/commit/8e06824cf03cf77e7f32265fd82192cd3fe76145))
* remove unused admission webhook scaffold from manager ([#16](https://github.com/maverickd650/rss2discord-operator/issues/16)) ([6c2317e](https://github.com/maverickd650/rss2discord-operator/commit/6c2317e7be39f034c63a329d96489bcec60bc8c0))
* skip no-op status writes and reject malformed Interval/RetryInterval at apply time ([#17](https://github.com/maverickd650/rss2discord-operator/issues/17)) ([4e06d44](https://github.com/maverickd650/rss2discord-operator/commit/4e06d44aedd11a283c640d6a8bd847a4ac4a6865))

## [0.2.2](https://github.com/maverickd650/rss2discord-operator/compare/v0.2.1...v0.2.2) (2026-06-20)


### Bug Fixes

* disable informer cache for Secrets to match get-only RBAC ([#8](https://github.com/maverickd650/rss2discord-operator/issues/8)) ([b8a1271](https://github.com/maverickd650/rss2discord-operator/commit/b8a1271f6c9940e81fa5097555d6ff81c5da8900))

## [0.2.1](https://github.com/maverickd650/rss2discord-operator/compare/v0.2.0...v0.2.1) (2026-06-20)


### Bug Fixes

* **chart:** point default image at ghcr.io drop CRDs by default on uninstall ([#6](https://github.com/maverickd650/rss2discord-operator/issues/6)) ([ada6b97](https://github.com/maverickd650/rss2discord-operator/commit/ada6b9788f72d5fe8cb8e67f43ea6a7faa243109))

## [0.2.0](https://github.com/maverickd650/rss2discord-operator/compare/v0.1.0...v0.2.0) (2026-06-20)


### Features

* **init:** initial commit ([0a6f662](https://github.com/maverickd650/rss2discord-operator/commit/0a6f66260e153d241b5adc3563aa35623825da44))
* **perf:** performance and optimisation pass ([#4](https://github.com/maverickd650/rss2discord-operator/issues/4)) ([5d25cc7](https://github.com/maverickd650/rss2discord-operator/commit/5d25cc74c328276571c92271de62d89db1b3e5b7))


### Bug Fixes

* **ci:** efficiency ([#5](https://github.com/maverickd650/rss2discord-operator/issues/5)) ([ba6e7cb](https://github.com/maverickd650/rss2discord-operator/commit/ba6e7cb9c4aea889126a9105fdd775e9cf189a82))
