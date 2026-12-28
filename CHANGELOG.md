# Changelog

## [0.7.1](https://github.com/alrayyes/scaffold-go-api/compare/v0.7.0...v0.7.1) (2026-12-28)


### Bug Fixes

* wait for in-flight requests on shutdown ([#179](https://github.com/alrayyes/scaffold-go-api/issues/179)) ([9ddbe98](https://github.com/alrayyes/scaffold-go-api/commit/9ddbe98e00e69ec990f8248940a2a74c59b849e6))

## [0.7.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.6.3...v0.7.0) (2026-12-28)


### Features

* read commands and settings with cobra ([#177](https://github.com/alrayyes/scaffold-go-api/issues/177)) ([1af92eb](https://github.com/alrayyes/scaffold-go-api/commit/1af92eb135a852731e3d0d0ff4d1dcbc26888387))

## [0.6.3](https://github.com/alrayyes/scaffold-go-api/compare/v0.6.2...v0.6.3) (2026-12-28)


### Bug Fixes

* **ci:** scan for secrets on every push ([#175](https://github.com/alrayyes/scaffold-go-api/issues/175)) ([efffb3c](https://github.com/alrayyes/scaffold-go-api/commit/efffb3c2c86ccc2bdeb43b48bcdf0343b8866666))

## [0.6.2](https://github.com/alrayyes/scaffold-go-api/compare/v0.6.1...v0.6.2) (2026-12-25)


### Bug Fixes

* **ci:** move every golang pin of the minor in the go bump ([#167](https://github.com/alrayyes/scaffold-go-api/issues/167)) ([34c5e6b](https://github.com/alrayyes/scaffold-go-api/commit/34c5e6b6e57765d51b66dbf52f2d7c14f6fb0f60))

## [0.6.1](https://github.com/alrayyes/scaffold-go-api/compare/v0.6.0...v0.6.1) (2026-12-25)


### Bug Fixes

* **deps:** build with go 1.26.12 ([#164](https://github.com/alrayyes/scaffold-go-api/issues/164)) ([db21d11](https://github.com/alrayyes/scaffold-go-api/commit/db21d110def8eea2c035e79874a49a459b540549))

## [0.6.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.9...v0.6.0) (2026-12-21)


### Features

* **api:** answer errors as problem details ([#153](https://github.com/alrayyes/scaffold-go-api/issues/153)) ([33c095a](https://github.com/alrayyes/scaffold-go-api/commit/33c095aaa2c56b1b2e6ef606b70b6845c8f58a37))

## [0.5.9](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.8...v0.5.9) (2026-12-17)


### Bug Fixes

* **ci:** link the coverage page back with sed, not perl ([#144](https://github.com/alrayyes/scaffold-go-api/issues/144)) ([f73c719](https://github.com/alrayyes/scaffold-go-api/commit/f73c71901b72190fd08e0718ffed47a2fb710799)), closes [#143](https://github.com/alrayyes/scaffold-go-api/issues/143)

## [0.5.8](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.7...v0.5.8) (2026-12-17)


### Bug Fixes

* **ci:** link the coverage page back to the reports page ([#141](https://github.com/alrayyes/scaffold-go-api/issues/141)) ([d251009](https://github.com/alrayyes/scaffold-go-api/commit/d251009edcccc5708a3d0f464947b5f3d51b39eb)), closes [#140](https://github.com/alrayyes/scaffold-go-api/issues/140)

## [0.5.7](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.6...v0.5.7) (2026-12-04)


### Bug Fixes

* **ci:** keep tool image pins outside .github/ ([#123](https://github.com/alrayyes/scaffold-go-api/issues/123)) ([21b7708](https://github.com/alrayyes/scaffold-go-api/commit/21b7708849be6c128890e9c08aa554bdfaa88d2f))

## [0.5.6](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.5...v0.5.6) (2026-11-30)


### Bug Fixes

* **prose:** refetch Vale styles when a pin changes ([#98](https://github.com/alrayyes/scaffold-go-api/issues/98)) ([f26e34a](https://github.com/alrayyes/scaffold-go-api/commit/f26e34a295ce01e2517cd00a0ea00568bee6ff67))

## [0.5.5](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.4...v0.5.5) (2026-11-30)


### Bug Fixes

* **ci:** pin the Vale style packages ([#95](https://github.com/alrayyes/scaffold-go-api/issues/95)) ([4c54f3d](https://github.com/alrayyes/scaffold-go-api/commit/4c54f3d9c515a7de1ff307dd648142b2f98d1812))

## [0.5.4](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.3...v0.5.4) (2026-10-31)


### Bug Fixes

* **ci:** drop build provenance so releases pass on free-plan private repos ([#76](https://github.com/alrayyes/scaffold-go-api/issues/76)) ([1fad3b5](https://github.com/alrayyes/scaffold-go-api/commit/1fad3b5032ff2b97f1d00c8e89b55fd04c6f1f8a)), closes [#75](https://github.com/alrayyes/scaffold-go-api/issues/75)

## [0.5.3](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.2...v0.5.3) (2026-10-28)


### Bug Fixes

* **ci:** stop release-auto-merge cancelling its own labeled run ([#73](https://github.com/alrayyes/scaffold-go-api/issues/73)) ([fff93dd](https://github.com/alrayyes/scaffold-go-api/commit/fff93ddbe06babdbd43566dd3bc17c4d14dc3e1f))

## [0.5.2](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.1...v0.5.2) (2026-10-15)


### Bug Fixes

* **ci:** run release-auto-merge when the autorelease label is added ([#60](https://github.com/alrayyes/scaffold-go-api/issues/60)) ([01b59a9](https://github.com/alrayyes/scaffold-go-api/commit/01b59a99d638e1b37609d83223c32e2088e32c8e)), closes [#59](https://github.com/alrayyes/scaffold-go-api/issues/59)

## [0.5.1](https://github.com/alrayyes/scaffold-go-api/compare/v0.5.0...v0.5.1) (2026-10-09)


### Bug Fixes

* **hooks:** run golangci-lint and redocly only at pre-push ([#55](https://github.com/alrayyes/scaffold-go-api/issues/55)) ([0acf026](https://github.com/alrayyes/scaffold-go-api/commit/0acf0261d22adfec210298d5642e9a779e403c20))

## [0.5.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.4.2...v0.5.0) (2026-09-22)


### Features

* **docs:** publish OpenAPI docs to GitHub Pages ([e3b419a](https://github.com/alrayyes/scaffold-go-api/commit/e3b419ab3644cdc117600a0d85e0e97febc593ab))
* **docs:** publish OpenAPI docs to GitHub Pages ([bf897fd](https://github.com/alrayyes/scaffold-go-api/commit/bf897fd3c252e295969d61ed7e7b72d485f969ba))

## [0.4.2](https://github.com/alrayyes/scaffold-go-api/compare/v0.4.1...v0.4.2) (2026-09-10)


### Bug Fixes

* **ci:** skip Codecov upload on Dependabot-triggered test runs ([#38](https://github.com/alrayyes/scaffold-go-api/issues/38)) ([b40426c](https://github.com/alrayyes/scaffold-go-api/commit/b40426ca7fb59b4d57a7c9fbc6528e23e03389f2)), closes [#37](https://github.com/alrayyes/scaffold-go-api/issues/37)

## [0.4.1](https://github.com/alrayyes/scaffold-go-api/compare/v0.4.0...v0.4.1) (2026-09-10)


### Bug Fixes

* **ci:** report_type is underscore-separated, not report-type ([#35](https://github.com/alrayyes/scaffold-go-api/issues/35)) ([ec61150](https://github.com/alrayyes/scaffold-go-api/commit/ec61150145c4d6d9bfea7cee3e8780721f283840))

## [0.4.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.3.1...v0.4.0) (2026-09-10)


### Features

* **ci:** add Codecov Test Analytics ([#31](https://github.com/alrayyes/scaffold-go-api/issues/31)) ([7e0bea1](https://github.com/alrayyes/scaffold-go-api/commit/7e0bea178d675cfc9dcc1aa89ff95aab0d340402)), closes [#27](https://github.com/alrayyes/scaffold-go-api/issues/27)


### Bug Fixes

* **hooks:** exclude .claude/** from the pre-commit vale check ([#30](https://github.com/alrayyes/scaffold-go-api/issues/30)) ([c33cc2a](https://github.com/alrayyes/scaffold-go-api/commit/c33cc2a96f9748b21942d121bec0ad1bdaa01df4))

## [0.3.1](https://github.com/alrayyes/scaffold-go-api/compare/v0.3.0...v0.3.1) (2026-09-09)


### Bug Fixes

* **deps:** downgrade bun.lock to lockfileVersion 1 for Dependabot ([#23](https://github.com/alrayyes/scaffold-go-api/issues/23)) ([30cb0ff](https://github.com/alrayyes/scaffold-go-api/commit/30cb0ff933f6b6ab58af4f12e1c68749893b164c))

## [0.3.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.2.0...v0.3.0) (2026-08-30)


### Features

* **ci:** upload coverage to Codecov ([#6](https://github.com/alrayyes/scaffold-go-api/issues/6)) ([e683266](https://github.com/alrayyes/scaffold-go-api/commit/e6832669b97846d265610c8b5ae9015dbdc9c25c))

## [0.2.0](https://github.com/alrayyes/scaffold-go-api/compare/v0.1.0...v0.2.0) (2026-08-28)


### Features

* add health and widget handlers ([#5](https://github.com/alrayyes/scaffold-go-api/issues/5)) ([70f9556](https://github.com/alrayyes/scaffold-go-api/commit/70f9556dd165793a453c954d07733115f48e6ac3))
* **ci:** add -coverpkg to the coverage run ([#19](https://github.com/alrayyes/scaffold-go-api/issues/19)) ([a89c59d](https://github.com/alrayyes/scaffold-go-api/commit/a89c59d098fed61defe48f58f24c85361c3b00ca))
* restore GitHub-native scaffold from pre-migration history ([6b04c98](https://github.com/alrayyes/scaffold-go-api/commit/6b04c9881520701a14329ec46d91f388ea4ec97e))


### Bug Fixes

* bump pinned bun to 1.4.0, matching the Forgejo scaffold's version ([92f1b16](https://github.com/alrayyes/scaffold-go-api/commit/92f1b1662c78b410599bd9f93e87c400bfab1550))
* **deps:** bump github.com/stretchr/testify in the go-dependencies group ([#1](https://github.com/alrayyes/scaffold-go-api/issues/1)) ([e51471c](https://github.com/alrayyes/scaffold-go-api/commit/e51471cfd7cb883d7f0a173416b2ffe96f8a3d5f))
* **go:** move the handler package into internal/, per go.md ([#11](https://github.com/alrayyes/scaffold-go-api/issues/11)) ([6d2da2e](https://github.com/alrayyes/scaffold-go-api/commit/6d2da2e140ec8ce6b229993601cc24e6d6630a5b))
* **release:** set force_token so goreleaser stops fighting the runner's GITHUB_TOKEN ([#8](https://github.com/alrayyes/scaffold-go-api/issues/8)) ([c09e081](https://github.com/alrayyes/scaffold-go-api/commit/c09e0815ecb13d16c9c6ae00121b6ce30060d40a))
* **release:** stop using the non-existent goreleaser-action on Forgejo ([fe7e6ce](https://github.com/alrayyes/scaffold-go-api/commit/fe7e6cef25b7f8e961fe96b5f93ec6e29c39ad39))
* Update dependency @redocly/cli to v2.47.0 ([1ac3a1f](https://github.com/alrayyes/scaffold-go-api/commit/1ac3a1f815872a848038052e84de4ee48840e404))

## [1.0.2](https://git.higherlearning.eu/alrayyes/scaffold-go-api/compare/v1.0.1...v1.0.2) (2026-08-28)

## [1.0.1](https://git.higherlearning.eu/alrayyes/scaffold-go-api/compare/v1.0.0...v1.0.1) (2026-08-25)

## 1.0.0 (2026-08-25)

Written by release-please from the Conventional Commits on `main`, starting
with this repo's first `feat:` or `fix:` commit. Nothing to show yet.
