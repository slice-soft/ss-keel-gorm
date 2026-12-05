# Changelog

## [1.10.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.10.0...v1.10.1) (2026-12-05)


### Bug Fixes

* **deps:** require ss-keel-core v0.17.0 ([#47](https://github.com/slice-soft/ss-keel-gorm/issues/47)) ([67a428f](https://github.com/slice-soft/ss-keel-gorm/commit/67a428f2a355b6abd508a466d59ab96c3f4b50ff))

## [1.10.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.9.0...v1.10.0) (2026-11-30)


### Features

* require Go 1.26 ([#45](https://github.com/slice-soft/ss-keel-gorm/issues/45)) ([91f55db](https://github.com/slice-soft/ss-keel-gorm/commit/91f55db3b693e5a0b84ff651a3eafcc80f47e1c0))

## [1.9.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.8.1...v1.9.0) (2026-11-30)


### Features

* FindPage with scopes; FindAll orders and normalizes pages ([#43](https://github.com/slice-soft/ss-keel-gorm/issues/43)) ([2d9ba80](https://github.com/slice-soft/ss-keel-gorm/commit/2d9ba80f2ecfc1bc55b7afbec0dc128192e1d248))

## [1.8.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.8.0...v1.8.1) (2026-11-29)


### Bug Fixes

* tracing of subqueries and aliased tables, Go 1.25.0 ([#41](https://github.com/slice-soft/ss-keel-gorm/issues/41)) ([aca7bd9](https://github.com/slice-soft/ss-keel-gorm/commit/aca7bd9c3cfd053a95c7952bd2531302a0ba2824))

## [1.8.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.7.2...v1.8.0) (2026-11-28)


### Features

* OpenTelemetry span per query ([#38](https://github.com/slice-soft/ss-keel-gorm/issues/38)) ([844d6e5](https://github.com/slice-soft/ss-keel-gorm/commit/844d6e5f7ea5e46f3a7e3e2952a81e58a08f2481))

## [1.7.2](https://github.com/slice-soft/ss-keel-gorm/compare/v1.7.1...v1.7.2) (2026-11-28)


### Bug Fixes

* use a pure-Go SQLite driver ([#36](https://github.com/slice-soft/ss-keel-gorm/issues/36)) ([67093b7](https://github.com/slice-soft/ss-keel-gorm/commit/67093b7735d8e1fa5cd95eb190bd2154ad62ce04))

## [1.7.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.7.0...v1.7.1) (2026-05-08)


### Bug Fixes

* update logger type in setupGorm function for compatibility ([#34](https://github.com/slice-soft/ss-keel-gorm/issues/34)) ([31eefe0](https://github.com/slice-soft/ss-keel-gorm/commit/31eefe0aa0c01075b119b7ef94f9931a04305675))

## [1.7.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.6.0...v1.7.0) (2026-04-22)


### Features

* update keel-addon.json to include environment variable examples for database configuration ([#29](https://github.com/slice-soft/ss-keel-gorm/issues/29)) ([59d02d8](https://github.com/slice-soft/ss-keel-gorm/commit/59d02d872c4381b79013dd2f2682aa37cebb5dfb))

## [1.6.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.5.1...v1.6.0) (2026-03-25)


### Features

* enhance GORM addon with new environment variables and default configurations ([#26](https://github.com/slice-soft/ss-keel-gorm/issues/26)) ([35c84d3](https://github.com/slice-soft/ss-keel-gorm/commit/35c84d3cc3e8d537c45720ba215025ed09a8f32e))

## [1.5.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.5.0...v1.5.1) (2026-03-25)


### Bug Fixes

* Update ss-keel-core dependency to v0.10.0 in go.mod and go.sum ([#24](https://github.com/slice-soft/ss-keel-gorm/issues/24)) ([3089ee4](https://github.com/slice-soft/ss-keel-gorm/commit/3089ee46a92f425882fefd330ad902ff239041e3))

## [1.5.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.4.3...v1.5.0) (2026-03-25)


### Features

* implement GORM addon with event handling and devpanel integration ([#22](https://github.com/slice-soft/ss-keel-gorm/issues/22)) ([cd63a12](https://github.com/slice-soft/ss-keel-gorm/commit/cd63a1297a40a6858e685b606afcad27f5ed3ca3))

## [1.4.3](https://github.com/slice-soft/ss-keel-gorm/compare/v1.4.2...v1.4.3) (2026-03-17)


### Bug Fixes

* update setup process in README and keel-addon.json for GORM integration ([#19](https://github.com/slice-soft/ss-keel-gorm/issues/19)) ([0c2536e](https://github.com/slice-soft/ss-keel-gorm/commit/0c2536e736b8e3a18380445801f937a6cac9ce75))

## [1.4.2](https://github.com/slice-soft/ss-keel-gorm/compare/v1.4.1...v1.4.2) (2026-03-17)


### Bug Fixes

* update anchor in keel-addon.json for setupDatabase code block ([#17](https://github.com/slice-soft/ss-keel-gorm/issues/17)) ([15410c6](https://github.com/slice-soft/ss-keel-gorm/commit/15410c69b133786db6bceea639aa52d1145bac19))

## [1.4.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.4.0...v1.4.1) (2026-03-17)


### Bug Fixes

* update entity timestamps to use milliseconds and enhance migration deprecation warnings ([#13](https://github.com/slice-soft/ss-keel-gorm/issues/13)) ([9e73cd3](https://github.com/slice-soft/ss-keel-gorm/commit/9e73cd3a18fb7aac3141e416f80a1a46fd7e63fc))

## [1.4.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.3.0...v1.4.0) (2026-03-16)


### Features

* implement BeforeCreate hook to generate UUID and add tests for entity creation ([#11](https://github.com/slice-soft/ss-keel-gorm/issues/11)) ([f1d0a59](https://github.com/slice-soft/ss-keel-gorm/commit/f1d0a59964f84f62bfcb8e78d98a6ddfb9751fad))

## [1.3.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.2.0...v1.3.0) (2026-03-15)


### Features

* add Patch method for partial updates and enhance documentation in repository ([#9](https://github.com/slice-soft/ss-keel-gorm/issues/9)) ([c6aaa0d](https://github.com/slice-soft/ss-keel-gorm/commit/c6aaa0d3bb76107422d9952c917d03889964f198))

## [1.2.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.1.0...v1.2.0) (2026-03-12)


### Features

* add EntityBase struct for database entity management ([#7](https://github.com/slice-soft/ss-keel-gorm/issues/7)) ([be64fe5](https://github.com/slice-soft/ss-keel-gorm/commit/be64fe57c73d474f12524544916f30cb2775e340))

## [1.1.0](https://github.com/slice-soft/ss-keel-gorm/compare/v1.0.1...v1.1.0) (2026-03-09)


### Features

* fix contracts ([#5](https://github.com/slice-soft/ss-keel-gorm/issues/5)) ([921937a](https://github.com/slice-soft/ss-keel-gorm/commit/921937a53f69bf23cb19e52c69d096de0cd1497f))

## [1.0.1](https://github.com/slice-soft/ss-keel-gorm/compare/v1.0.0...v1.0.1) (2026-03-06)


### Bug Fixes

* update database connection handling and improve error logging ([#3](https://github.com/slice-soft/ss-keel-gorm/issues/3)) ([02dfb70](https://github.com/slice-soft/ss-keel-gorm/commit/02dfb70fda9857d51113adfca70f173e2be1c627))

## 1.0.0 (2026-03-06)


### Features

* add gorm addon ([#1](https://github.com/slice-soft/ss-keel-gorm/issues/1)) ([48bb420](https://github.com/slice-soft/ss-keel-gorm/commit/48bb420488fc4788e09d733216a602c93db62d2e))
