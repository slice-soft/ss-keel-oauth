# Changelog

## [1.15.1](https://github.com/slice-soft/ss-keel-oauth/compare/v1.15.0...v1.15.1) (2026-12-05)


### Bug Fixes

* **deps:** require ss-keel-core v0.17.0 ([#48](https://github.com/slice-soft/ss-keel-oauth/issues/48)) ([d58565b](https://github.com/slice-soft/ss-keel-oauth/commit/d58565bc8ee5248bcee04a4a8b72bc22bc710bdc))

## [1.15.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.14.2...v1.15.0) (2026-11-30)


### Features

* require Go 1.26 ([#46](https://github.com/slice-soft/ss-keel-oauth/issues/46)) ([eca3aeb](https://github.com/slice-soft/ss-keel-oauth/commit/eca3aeb6060eb987b69ca4e57eaa38a4bc7702bf))

## [1.14.2](https://github.com/slice-soft/ss-keel-oauth/compare/v1.14.1...v1.14.2) (2026-11-30)


### Bug Fixes

* profile calls honour the callback timeout and trace ([#44](https://github.com/slice-soft/ss-keel-oauth/issues/44)) ([3249c49](https://github.com/slice-soft/ss-keel-oauth/commit/3249c49dd073960d1b5527d7db7bbe0ecc86fef7))

## [1.14.1](https://github.com/slice-soft/ss-keel-oauth/compare/v1.14.0...v1.14.1) (2026-11-30)


### Bug Fixes

* **deps:** require Go 1.25.0 again ([#42](https://github.com/slice-soft/ss-keel-oauth/issues/42)) ([3b4e0b7](https://github.com/slice-soft/ss-keel-oauth/commit/3b4e0b779150bd1323274d1e899ccdc4d416b3ee))

## [1.14.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.13.0...v1.14.0) (2026-11-30)


### Features

* trace the calls to the OAuth provider ([#40](https://github.com/slice-soft/ss-keel-oauth/issues/40)) ([89d1e5f](https://github.com/slice-soft/ss-keel-oauth/commit/89d1e5f6fafccc171afc033f5f8a93d659290ef1))

## [1.13.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.12.0...v1.13.0) (2026-11-30)


### Features

* relative RedirectURL resolved per request host ([#38](https://github.com/slice-soft/ss-keel-oauth/issues/38)) ([add55c1](https://github.com/slice-soft/ss-keel-oauth/commit/add55c1ab95e13588a1f3d2b491253443d53925b))

## [1.12.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.11.1...v1.12.0) (2026-11-30)


### Features

* verify OAuth state, PKCE, OnLogin and verified emails ([#36](https://github.com/slice-soft/ss-keel-oauth/issues/36)) ([c5d838e](https://github.com/slice-soft/ss-keel-oauth/commit/c5d838e245cbbe27d2430dc94582711492641582))


### Bug Fixes

* verify OAuth state, add PKCE, map logins to local users ([c5d838e](https://github.com/slice-soft/ss-keel-oauth/commit/c5d838e245cbbe27d2430dc94582711492641582))

## [1.11.1](https://github.com/slice-soft/ss-keel-oauth/compare/v1.11.0...v1.11.1) (2026-11-28)


### Bug Fixes

* stop advertising OAUTH_ENABLED_PROVIDERS ([#33](https://github.com/slice-soft/ss-keel-oauth/issues/33)) ([901bd38](https://github.com/slice-soft/ss-keel-oauth/commit/901bd38c0ee5d03ca0ab7bdf02cf9c56796c0462))

## [1.11.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.10.0...v1.11.0) (2026-05-08)


### Features

* update OAuth2 configuration to prioritize GitHub and remove Google/GitLab support ([#31](https://github.com/slice-soft/ss-keel-oauth/issues/31)) ([43a4df7](https://github.com/slice-soft/ss-keel-oauth/commit/43a4df7dff2399483cde27353a0bed9ebfc90b3f))

## [1.10.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.9.1...v1.10.0) (2026-04-22)


### Features

* Enhance OAuth configuration with structured properties and examples ([#26](https://github.com/slice-soft/ss-keel-oauth/issues/26)) ([26f48da](https://github.com/slice-soft/ss-keel-oauth/commit/26f48da1c0b8101403d5f9150664a2d508a1141f))

## [1.9.1](https://github.com/slice-soft/ss-keel-oauth/compare/v1.9.0...v1.9.1) (2026-03-26)


### Bug Fixes

* Update OAUTH_REDIRECT_BASE_URL example to use 127.0.0.1 ([#24](https://github.com/slice-soft/ss-keel-oauth/issues/24)) ([1f8a12a](https://github.com/slice-soft/ss-keel-oauth/commit/1f8a12a0cabc8f04f82c00a3c8a2ffaf4980c5f0))

## [1.9.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.8.0...v1.9.0) (2026-03-25)


### Features

* Add release badge to README for better visibility of versioning ([#15](https://github.com/slice-soft/ss-keel-oauth/issues/15)) ([f2001ee](https://github.com/slice-soft/ss-keel-oauth/commit/f2001ee9134d5d90587c3efaa92f5e6b00e54338))
* Add support for addon dependency and update OAuth redirect URL ([#5](https://github.com/slice-soft/ss-keel-oauth/issues/5)) ([9287227](https://github.com/slice-soft/ss-keel-oauth/commit/92872279b94506fe496e0bd77668c7e9c8980b6c))
* Add support for redirect mode and enhance environment variable configuration in OAuth setup ([#11](https://github.com/slice-soft/ss-keel-oauth/issues/11)) ([0ad2949](https://github.com/slice-soft/ss-keel-oauth/commit/0ad29499a7b539426c94ecde1d7e8e47406ecee6))
* Enhance OAuth configuration with new environment variables and validation for provider completeness ([#9](https://github.com/slice-soft/ss-keel-oauth/issues/9)) ([b2c483c](https://github.com/slice-soft/ss-keel-oauth/commit/b2c483cde533aac9dbee2a18a2c6d67cf7607c93))
* Implement OAuth addon with event handling and manifest support ([#17](https://github.com/slice-soft/ss-keel-oauth/issues/17)) ([09e5002](https://github.com/slice-soft/ss-keel-oauth/commit/09e5002ea43f60310190a87af5c7e9506b45c226))
* Implement OAuth2 authentication for Google, GitHub, and GitLab ([#1](https://github.com/slice-soft/ss-keel-oauth/issues/1)) ([29b5172](https://github.com/slice-soft/ss-keel-oauth/commit/29b51723ae09ad30552f7233f9fbd88228618b9e))
* Update OAuth configuration with new properties and defaults ([#21](https://github.com/slice-soft/ss-keel-oauth/issues/21)) ([067d21b](https://github.com/slice-soft/ss-keel-oauth/commit/067d21bdcdc047169876c0ff8b4d4ef73d661482))
* Update OAuth setup to replace jwtProvider in setupOAuth function ([#13](https://github.com/slice-soft/ss-keel-oauth/issues/13)) ([cb12ba8](https://github.com/slice-soft/ss-keel-oauth/commit/cb12ba8f4f4b31ef92faa033a4351126d19ef8f0))
* Update TokenSigner interface and replace usage with contracts package ([#3](https://github.com/slice-soft/ss-keel-oauth/issues/3)) ([658ae71](https://github.com/slice-soft/ss-keel-oauth/commit/658ae719b0763d35c4ea3c971d2d4465553a07be))


### Bug Fixes

* Update ss-keel-core dependency to v0.10.0 in go.mod and go.sum ([#19](https://github.com/slice-soft/ss-keel-oauth/issues/19)) ([84294d5](https://github.com/slice-soft/ss-keel-oauth/commit/84294d5823d7d01ca521ce5057d905600f27af5a))

## [1.8.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.7.1...v1.8.0) (2026-03-25)


### Features

* Update OAuth configuration with new properties and defaults ([#21](https://github.com/slice-soft/ss-keel-oauth/issues/21)) ([067d21b](https://github.com/slice-soft/ss-keel-oauth/commit/067d21bdcdc047169876c0ff8b4d4ef73d661482))

## [1.7.1](https://github.com/slice-soft/ss-keel-oauth/compare/v1.7.0...v1.7.1) (2026-03-25)


### Bug Fixes

* Update ss-keel-core dependency to v0.10.0 in go.mod and go.sum ([#19](https://github.com/slice-soft/ss-keel-oauth/issues/19)) ([84294d5](https://github.com/slice-soft/ss-keel-oauth/commit/84294d5823d7d01ca521ce5057d905600f27af5a))

## [1.7.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.6.0...v1.7.0) (2026-03-25)


### Features

* Implement OAuth addon with event handling and manifest support ([#17](https://github.com/slice-soft/ss-keel-oauth/issues/17)) ([09e5002](https://github.com/slice-soft/ss-keel-oauth/commit/09e5002ea43f60310190a87af5c7e9506b45c226))

## [1.6.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.5.0...v1.6.0) (2026-03-21)


### Features

* Add release badge to README for better visibility of versioning ([#15](https://github.com/slice-soft/ss-keel-oauth/issues/15)) ([f2001ee](https://github.com/slice-soft/ss-keel-oauth/commit/f2001ee9134d5d90587c3efaa92f5e6b00e54338))

## [1.5.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.4.0...v1.5.0) (2026-03-21)


### Features

* Update OAuth setup to replace jwtProvider in setupOAuth function ([#13](https://github.com/slice-soft/ss-keel-oauth/issues/13)) ([cb12ba8](https://github.com/slice-soft/ss-keel-oauth/commit/cb12ba8f4f4b31ef92faa033a4351126d19ef8f0))

## [1.4.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.3.0...v1.4.0) (2026-03-17)


### Features

* Add support for redirect mode and enhance environment variable configuration in OAuth setup ([#11](https://github.com/slice-soft/ss-keel-oauth/issues/11)) ([0ad2949](https://github.com/slice-soft/ss-keel-oauth/commit/0ad29499a7b539426c94ecde1d7e8e47406ecee6))

## [1.3.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.2.0...v1.3.0) (2026-03-17)


### Features

* Enhance OAuth configuration with new environment variables and validation for provider completeness ([#9](https://github.com/slice-soft/ss-keel-oauth/issues/9)) ([b2c483c](https://github.com/slice-soft/ss-keel-oauth/commit/b2c483cde533aac9dbee2a18a2c6d67cf7607c93))

## [1.2.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.1.0...v1.2.0) (2026-03-15)


### Features

* Add support for addon dependency and update OAuth redirect URL ([#5](https://github.com/slice-soft/ss-keel-oauth/issues/5)) ([9287227](https://github.com/slice-soft/ss-keel-oauth/commit/92872279b94506fe496e0bd77668c7e9c8980b6c))

## [1.1.0](https://github.com/slice-soft/ss-keel-oauth/compare/v1.0.0...v1.1.0) (2026-03-15)


### Features

* Update TokenSigner interface and replace usage with contracts package ([#3](https://github.com/slice-soft/ss-keel-oauth/issues/3)) ([658ae71](https://github.com/slice-soft/ss-keel-oauth/commit/658ae719b0763d35c4ea3c971d2d4465553a07be))

## 1.0.0 (2026-03-14)


### Features

* Implement OAuth2 authentication for Google, GitHub, and GitLab ([#1](https://github.com/slice-soft/ss-keel-oauth/issues/1)) ([29b5172](https://github.com/slice-soft/ss-keel-oauth/commit/29b51723ae09ad30552f7233f9fbd88228618b9e))
