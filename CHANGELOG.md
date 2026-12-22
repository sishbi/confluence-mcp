# Changelog

## [0.0.17](https://github.com/sishbi/confluence-mcp/compare/v0.0.16...v0.0.17) (2026-12-22)


### Features

* support scoped API tokens and token commands ([#49](https://github.com/sishbi/confluence-mcp/issues/49)) ([07f7896](https://github.com/sishbi/confluence-mcp/commit/07f78963a3144ab9527164b643406cf9c6df159f))

## [0.0.16](https://github.com/sishbi/confluence-mcp/compare/v0.0.15...v0.0.16) (2026-12-15)


### Features

* accept a space key in confluence_write create ([#45](https://github.com/sishbi/confluence-mcp/issues/45)) ([2302423](https://github.com/sishbi/confluence-mcp/commit/23024233b4ba8e6cebc36aa6926425512b7d7dea))

## [0.0.15](https://github.com/sishbi/confluence-mcp/compare/v0.0.14...v0.0.15) (2026-09-15)


### Bug Fixes

* emit postflight_steps in the Homebrew cask ([#42](https://github.com/sishbi/confluence-mcp/issues/42)) ([0023b47](https://github.com/sishbi/confluence-mcp/commit/0023b474d88dc19d2d4af9aa0e2204df2aee0757))

## [0.0.14](https://github.com/sishbi/confluence-mcp/compare/v0.0.13...v0.0.14) (2026-08-25)


### Features

* edit the page preamble with append ([#39](https://github.com/sishbi/confluence-mcp/issues/39)) ([b6062b1](https://github.com/sishbi/confluence-mcp/commit/b6062b17b60d2c5e7fb70f02ca0ba1c40210fe72))

## [0.0.13](https://github.com/sishbi/confluence-mcp/compare/v0.0.12...v0.0.13) (2026-08-24)


### Features

* rename a section heading during append/replace_section ([#36](https://github.com/sishbi/confluence-mcp/issues/36)) ([1c53f09](https://github.com/sishbi/confluence-mcp/commit/1c53f095f94750de76801f542e5ca3d84ecb395a))

## [0.0.12](https://github.com/sishbi/confluence-mcp/compare/v0.0.11...v0.0.12) (2026-08-14)


### Bug Fixes

* stop replace_section deleting nested subsections ([#33](https://github.com/sishbi/confluence-mcp/issues/33)) ([eda79f7](https://github.com/sishbi/confluence-mcp/commit/eda79f70dfaa920f578f545fc0c6275329867f39))

## [0.0.11](https://github.com/sishbi/confluence-mcp/compare/v0.0.10...v0.0.11) (2026-08-14)


### Bug Fixes

* honour section and next_page_token when page_ids is set ([#30](https://github.com/sishbi/confluence-mcp/issues/30)) ([bea064c](https://github.com/sishbi/confluence-mcp/commit/bea064c6f74255b83899de8fb999a15bc22a9c22))

## [0.0.10](https://github.com/sishbi/confluence-mcp/compare/v0.0.9...v0.0.10) (2026-08-12)


### Features

* add inline comments, threading and reply_comment ([#27](https://github.com/sishbi/confluence-mcp/issues/27)) ([7e42f4f](https://github.com/sishbi/confluence-mcp/commit/7e42f4f00e9ffd8e144cd11402827210a571ee30))

## [0.0.9](https://github.com/sishbi/confluence-mcp/compare/v0.0.8...v0.0.9) (2026-08-11)


### Features

* add end_of_section append position ([#24](https://github.com/sishbi/confluence-mcp/issues/24)) ([4999138](https://github.com/sishbi/confluence-mcp/commit/4999138f45523c61504c564fe7f8bda2b96607d3))

## [0.0.8](https://github.com/sishbi/confluence-mcp/compare/v0.0.7...v0.0.8) (2026-04-21)


### Bug Fixes

* resolve user mentions in comments and strip duplicate heading on replace_section ([#19](https://github.com/sishbi/confluence-mcp/issues/19)) ([01b8839](https://github.com/sishbi/confluence-mcp/commit/01b883926732e46e6a388e993a7cb00d26cb3e4c))

## [0.0.7](https://github.com/sishbi/confluence-mcp/compare/v0.0.6...v0.0.7) (2026-04-20)


### Features

* add --brew and --user install flags, unify docker logging ([#17](https://github.com/sishbi/confluence-mcp/issues/17)) ([e7871fd](https://github.com/sishbi/confluence-mcp/commit/e7871fdb122a5b599c6815793a2714d304a88afc))

## [0.0.6](https://github.com/sishbi/confluence-mcp/compare/v0.0.5...v0.0.6) (2026-04-20)


### Miscellaneous Chores

* trigger 0.0.6 release to exercise auto-merge cask flow ([#14](https://github.com/sishbi/confluence-mcp/issues/14)) ([61cc8e2](https://github.com/sishbi/confluence-mcp/commit/61cc8e28cc3b626fa57edddfc8ff9ba67074ff9d))

## [0.0.5](https://github.com/sishbi/confluence-mcp/compare/v0.0.4...v0.0.5) (2026-04-20)


### Bug Fixes

* give GoReleaser a branch name so cask PR mode works on same-repo ([#9](https://github.com/sishbi/confluence-mcp/issues/9)) ([a24ef6c](https://github.com/sishbi/confluence-mcp/commit/a24ef6ce20711c0c4acc7c3787e8cb92dc7e5ebf))

## [0.0.4](https://github.com/sishbi/confluence-mcp/compare/v0.0.3...v0.0.4) (2026-04-20)


### Continuous Integration

* route Homebrew cask bumps through a PR ([#7](https://github.com/sishbi/confluence-mcp/issues/7)) ([033a0c1](https://github.com/sishbi/confluence-mcp/commit/033a0c1e79fe9ce2378092438fbbb24f7e8c3ec2))

## [0.0.3](https://github.com/sishbi/confluence-mcp/compare/v0.0.2...v0.0.3) (2026-04-20)


### Documentation

* document the release-please-driven release flow ([#5](https://github.com/sishbi/confluence-mcp/issues/5)) ([5c86afe](https://github.com/sishbi/confluence-mcp/commit/5c86afec9810e76c01348b3f64c10465ad21fd5a))
