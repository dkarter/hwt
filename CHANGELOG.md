# Changelog

## [0.15.0](https://github.com/dkarter/hwt/compare/v0.14.0...v0.15.0) (2026-12-24)


### Features

* add Rex worktree support ([#64](https://github.com/dkarter/hwt/issues/64)) ([43e1594](https://github.com/dkarter/hwt/commit/43e1594d1f7816018c882951647ebdde98c37dfc))

## [0.14.0](https://github.com/dkarter/hwt/compare/v0.13.1...v0.14.0) (2026-12-07)


### Features

* support Git and Herdr worktree backends ([#62](https://github.com/dkarter/hwt/issues/62)) ([c6d09d7](https://github.com/dkarter/hwt/commit/c6d09d797b8a905e5281f36ef8fc248d7d6d5e00))

## [0.13.1](https://github.com/dkarter/hwt/compare/v0.13.0...v0.13.1) (2026-11-18)


### Bug Fixes

* finish cleanup before workspace closure ([#59](https://github.com/dkarter/hwt/issues/59)) ([b293f8f](https://github.com/dkarter/hwt/commit/b293f8f5ee2421229e4a415e35a83381fa3f060c))

## [0.13.0](https://github.com/dkarter/hwt/compare/v0.12.0...v0.13.0) (2026-11-02)


### Features

* pass review arguments after -- ([#56](https://github.com/dkarter/hwt/issues/56)) ([822b195](https://github.com/dkarter/hwt/commit/822b195ae0869ca4725a5e38af3d69aad8042cca))

## [0.12.0](https://github.com/dkarter/hwt/compare/v0.11.1...v0.12.0) (2026-10-22)


### Features

* expose ticket metadata to lifecycle hooks ([#53](https://github.com/dkarter/hwt/issues/53)) ([cd5c67b](https://github.com/dkarter/hwt/commit/cd5c67bb52b3dd818fef37a88db6a7c99c90a6f9))

## [0.11.1](https://github.com/dkarter/hwt/compare/v0.11.0...v0.11.1) (2026-10-05)


### Bug Fixes

* preserve terminal stderr for ticket pickers ([#39](https://github.com/dkarter/hwt/issues/39)) ([a1d09d4](https://github.com/dkarter/hwt/commit/a1d09d4f04ba151515aee961813d5da8e3e56e9a))

## [0.11.0](https://github.com/dkarter/hwt/compare/v0.10.1...v0.11.0) (2026-10-03)


### Features

* check out branches and PRs in worktrees ([c9a3006](https://github.com/dkarter/hwt/commit/c9a3006879479a0bfa3f9a4379385e3dbc283a34))
* support async worktree removal hooks ([9a2d60d](https://github.com/dkarter/hwt/commit/9a2d60ddeee8e3853678325f3d0d1411ad9e07ab))


### Bug Fixes

* review original branches with explicit reuse ([18eee7b](https://github.com/dkarter/hwt/commit/18eee7b5d128c6f0e7ca7b2ea20d3f8b4128cdfd))

## [0.10.1](https://github.com/dkarter/hwt/compare/v0.10.0...v0.10.1) (2026-10-03)


### Bug Fixes

* reuse existing branch worktrees ([2b95159](https://github.com/dkarter/hwt/commit/2b95159de20d9b30384a7c37fdece01f087fd0e2)), closes [#36](https://github.com/dkarter/hwt/issues/36)

## [0.10.0](https://github.com/dkarter/hwt/compare/v0.9.1...v0.10.0) (2026-09-19)


### Features

* add worktree removal hooks ([36b87a5](https://github.com/dkarter/hwt/commit/36b87a5fa9ce19929597a720e8e7025e13be0988))

## [0.9.1](https://github.com/dkarter/hwt/compare/v0.9.0...v0.9.1) (2026-09-14)


### Bug Fixes

* normalize positional branch titles ([38fbb03](https://github.com/dkarter/hwt/commit/38fbb03c838424ec9c4788442b5225cdee0c73e3))

## [0.9.0](https://github.com/dkarter/hwt/compare/v0.8.0...v0.9.0) (2026-09-14)


### Features

* cache named URLs ([#32](https://github.com/dkarter/hwt/issues/32)) ([b8a2e08](https://github.com/dkarter/hwt/commit/b8a2e080337895259e72a86f50e183e97f1ce726))

## [0.8.0](https://github.com/dkarter/hwt/compare/v0.7.0...v0.8.0) (2026-09-14)


### Features

* add default repository URL ([#30](https://github.com/dkarter/hwt/issues/30)) ([6decf07](https://github.com/dkarter/hwt/commit/6decf076a533c601d571b254d13cf36a3c445e94))

## [0.7.0](https://github.com/dkarter/hwt/compare/v0.6.1...v0.7.0) (2026-09-14)


### Features

* add configurable preview URLs ([248dd6c](https://github.com/dkarter/hwt/commit/248dd6cbee116a59bf8889da567b8d76165bab78))
* add configurable ticket commands ([#22](https://github.com/dkarter/hwt/issues/22)) ([2ec9d38](https://github.com/dkarter/hwt/commit/2ec9d387a651fc37c11ab4a0b6f2b61e4c86b645))
* add local DNS for worktrees ([1e866bd](https://github.com/dkarter/hwt/commit/1e866bd67bc3589bc3ac5b1422b35c8977b02db1))
* add named dynamic URLs ([ef88207](https://github.com/dkarter/hwt/commit/ef88207054480031e5446e6a85a3fda3311a8a60))
* add per-worktree environments ([c9dc9af](https://github.com/dkarter/hwt/commit/c9dc9afd05494bb171c37cb4207b818b2a4fe2e8))
* add PR review workspaces ([c3cb44e](https://github.com/dkarter/hwt/commit/c3cb44ed2dd892109360e93f41fc2e02c4d91d67))
* add URL display labels ([#25](https://github.com/dkarter/hwt/issues/25)) ([1c0215d](https://github.com/dkarter/hwt/commit/1c0215d7f48c422cf41ccc186ed772e1af31ef6f))
* add zero-setup localhost URLs ([#23](https://github.com/dkarter/hwt/issues/23)) ([359384b](https://github.com/dkarter/hwt/commit/359384bc972445ec2338a4af4061a67fb3a4fadb))
* create worktrees from descriptions ([dee16d3](https://github.com/dkarter/hwt/commit/dee16d367d2b074da0b4911e6625fc4e798cc668))
* expose named service URLs ([#27](https://github.com/dkarter/hwt/issues/27)) ([44562a4](https://github.com/dkarter/hwt/commit/44562a46a7d800d1ad08152c2069537c51f63087))
* make URL commands configurable ([#21](https://github.com/dkarter/hwt/issues/21)) ([3391ab6](https://github.com/dkarter/hwt/commit/3391ab6f4e15e299a2c6f673cfa3972ff6be7ffd))
* open pull request URLs ([3824d3f](https://github.com/dkarter/hwt/commit/3824d3f92851db461d5b88741183e292f9f644e7))
* publish immutable development builds ([d8bf251](https://github.com/dkarter/hwt/commit/d8bf25150b8ffc71b79eef4718702eb9ab293052))
* publish main development builds ([e2172a6](https://github.com/dkarter/hwt/commit/e2172a6681cc3bf723f9b9906acfb1cb04473ddf))
* support pull request review commands ([#29](https://github.com/dkarter/hwt/issues/29)) ([afddf71](https://github.com/dkarter/hwt/commit/afddf71cbce6a5028adb93c689c593662da54983))


### Bug Fixes

* detect occupied loopback ports ([a6e2a1d](https://github.com/dkarter/hwt/commit/a6e2a1dd93f9b7832386d0b8dd25b08bcebf85fa))
* isolate git test environments ([3ab15bc](https://github.com/dkarter/hwt/commit/3ab15bc1c56b5b756f494070236884091a4f954a))
* make release commands repository explicit ([b654214](https://github.com/dkarter/hwt/commit/b654214f4f2978f247b4bb04741b5d630d3c75b3))
* remove publish job git dependency ([3bb4dc5](https://github.com/dkarter/hwt/commit/3bb4dc5ed3dec4a8c95cfdc4dd43ee3872801222))
* skip development changelog auth ([49eb818](https://github.com/dkarter/hwt/commit/49eb818d6d4ba7595048040bd9de71b845afd1d5))
* skip missing PR URLs in URL list ([#24](https://github.com/dkarter/hwt/issues/24)) ([ecc7da0](https://github.com/dkarter/hwt/commit/ecc7da0afde5c4da02d4d43bf4128fb0522fced3))

## [0.6.1](https://github.com/dkarter/hwt/compare/v0.6.0...v0.6.1) (2026-08-29)


### Bug Fixes

* resolve hwt outside plugin config ([70d1a65](https://github.com/dkarter/hwt/commit/70d1a650a3c06975301f7c3abd51d81b4517925c))

## [0.6.0](https://github.com/dkarter/hwt/compare/v0.5.0...v0.6.0) (2026-08-29)


### Features

* add Herdr plugin management ([9e63f79](https://github.com/dkarter/hwt/commit/9e63f79ffbaf68e475e1dba1de3d3c8624ae7234))


### Bug Fixes

* resolve mise hwt after updates ([e2b1fb7](https://github.com/dkarter/hwt/commit/e2b1fb71722f0d573827d2bc06e04a0de54240f2))

## [0.5.0](https://github.com/dkarter/hwt/compare/v0.4.1...v0.5.0) (2026-08-29)


### Features

* copy files into Herdr worktrees ([d4a9822](https://github.com/dkarter/hwt/commit/d4a9822f5c45a6a6e0789bffc07f9442ec21cc40))

## [0.4.1](https://github.com/dkarter/hwt/compare/v0.4.0...v0.4.1) (2026-08-08)


### Bug Fixes

* remove duplicate TUI titles ([4ec7cfd](https://github.com/dkarter/hwt/commit/4ec7cfd8e08d7b58d2918673dad404d65ee74d88))
* report incompatible hwt plugin binary ([276e2e0](https://github.com/dkarter/hwt/commit/276e2e098f1f3e9717715d7df1eaa4f9f0a53344))

## [0.4.0](https://github.com/dkarter/hwt/compare/v0.3.0...v0.4.0) (2026-08-07)


### Features

* add interactive Herdr worktree plugin ([5aaedb0](https://github.com/dkarter/hwt/commit/5aaedb09077f3680ef8fe3813ccd8355e8fc7d74))
* add interactive worktree comparison ([e9a04e3](https://github.com/dkarter/hwt/commit/e9a04e38c796fe7a04d305c7e7fe3adcbbc475df))


### Bug Fixes

* refine interactive TUI controls ([3ba81ca](https://github.com/dkarter/hwt/commit/3ba81ca31525e1345d830906d4b27d949e7846fd))

## [0.3.0](https://github.com/dkarter/hwt/compare/v0.2.0...v0.3.0) (2026-08-06)


### Features

* add website and documentation ([34879c8](https://github.com/dkarter/hwt/commit/34879c8ae0d69a1de9c7f443d01a8db679962221))
* animate coordinated worktree creation ([188b0ae](https://github.com/dkarter/hwt/commit/188b0aed4d28847aa2e0c8df8b5998b672b3d0d3))
* expose canonical hwt skill ([#8](https://github.com/dkarter/hwt/issues/8)) ([8909b85](https://github.com/dkarter/hwt/commit/8909b85fb11b61a160155bd3f36af11583f0f13c))
* improve docs navigation ([29cc1a0](https://github.com/dkarter/hwt/commit/29cc1a017108ee9d4d28d6421f92b4e5ec62cb43))
* sharpen homepage messaging ([0d3ebb7](https://github.com/dkarter/hwt/commit/0d3ebb74f7055a33925ce6bf16ef56ccc09000a5))


### Bug Fixes

* polish worktree status animation ([f3cd4f1](https://github.com/dkarter/hwt/commit/f3cd4f1a59e6caec72b34d99cfa1bef9e5cfc20c))
* synchronize worktree tree animation ([be91be0](https://github.com/dkarter/hwt/commit/be91be04e51b30935f439809bbe9a94f76cdfc38))

## [0.2.0](https://github.com/dkarter/hwt/compare/v0.1.1...v0.2.0) (2026-08-05)


### Features

* add configurable copy strategies ([190b4ec](https://github.com/dkarter/hwt/commit/190b4ec62c4b7988d980f49429703d2ede9e1dc0))

## [0.1.1](https://github.com/dkarter/hwt/compare/v0.1.0...v0.1.1) (2026-08-05)


### Bug Fixes

* exclude generated changelog from formatting ([59e969a](https://github.com/dkarter/hwt/commit/59e969a95c7caf04ba84da5f9e7ed424387f0d4f))

## 0.1.0 (2026-08-05)


### Features

* add deterministic Herdr worktree orchestration ([bf75191](https://github.com/dkarter/hwt/commit/bf75191f9220eba2300aed57fb7b67e078b39677))


### Bug Fixes

* bootstrap releases through Release Please ([534a09e](https://github.com/dkarter/hwt/commit/534a09ec9b9e81263f7b95ee7975fd2ccfc5405e))
* configure release automation ([eb9c1ed](https://github.com/dkarter/hwt/commit/eb9c1ed4f6d7d6a023640d6b65ab2efaa2135b89))
* keep prereleases below version one ([de9b2d1](https://github.com/dkarter/hwt/commit/de9b2d1b9bfbcd858691945d0d4da8aec8df0877))
* set initial release version ([7876141](https://github.com/dkarter/hwt/commit/787614187acf3b6435c61ba29858755e5c4ab6c6))
