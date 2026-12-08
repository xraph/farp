# Changelog

All notable changes to FARP will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.3.2](https://github.com/xraph/farp/compare/v1.3.1...v1.3.2) (2026-12-08)


### Bug Fixes

* **types:** let routes declare their own max request body size ([#36](https://github.com/xraph/farp/issues/36)) ([cbfbecf](https://github.com/xraph/farp/commit/cbfbecfde792602311514c63c7838636769af436))

## [1.3.1](https://github.com/xraph/farp/compare/v1.3.0...v1.3.1) (2026-08-01)


### Bug Fixes

* **deps:** clear all 11 critical advisories ([#24](https://github.com/xraph/farp/issues/24)) ([0aa9069](https://github.com/xraph/farp/commit/0aa90696c43010533e9335a4c1ee101af751ae43))

## [1.3.0](https://github.com/xraph/farp/compare/v1.2.0...v1.3.0) (2026-04-12)


### Features

* add discovery sub-module tagging to release workflow and create updatemod.sh script for Go module management ([ac0fe18](https://github.com/xraph/farp/commit/ac0fe18c2a91565bb48fd47e5ee729fd0bfeedfa))


### Bug Fixes

* improve comments for clarity and exclude gosec false positives in linting configuration ([fe6e3bd](https://github.com/xraph/farp/commit/fe6e3bdc1b855cb09bcd644562b50b3bfc7a4a9f))
* update version compatibility tests and protocol constants to reflect version 1.2.0 ([2298e9f](https://github.com/xraph/farp/commit/2298e9fbeeed2d11e0ae8a44d304986d0432e0eb))

## [1.2.0](https://github.com/xraph/farp/compare/v1.1.0...v1.2.0) (2026-04-12)


### Features

* add discovery module release workflow with testing and verification steps ([d2dcdce](https://github.com/xraph/farp/commit/d2dcdce56d9a6cc11e162fc1a9eae03c198548ab))

## [1.1.0](https://github.com/xraph/farp/compare/v1.0.2...v1.1.0) (2026-04-12)


### Features

* add collapse_service_tags option to MergerConfig and implement default method for Merger ([6f1a987](https://github.com/xraph/farp/commit/6f1a9874c2a6e3a974ce94a510e2a7acd8de5979))
* add path matching and rules for API route inclusion/exclusion ([52f9c46](https://github.com/xraph/farp/commit/52f9c4602a7cd011efabdc10c7f9c717be823a7d))
* Enhance OpenAPI provider to build paths from application routes ([8407831](https://github.com/xraph/farp/commit/840783156bb70d2635d3de053cda2c8fe7e952af))
* Enhance service routing capabilities with route table and checksum ([5f25ffb](https://github.com/xraph/farp/commit/5f25ffb4fda698e87544d275da3df30ea4be0d1e))
* implement v1.1.0 service discovery, manifest route checksums, and extended specification documentation ([09ce459](https://github.com/xraph/farp/commit/09ce4596ad254fe645a481cc4eb04e5c48c53ce4))
* update release workflow to support manual triggers and improve CI status checks ([3162b6c](https://github.com/xraph/farp/commit/3162b6ca6163f2b811e82016ce69af642f50e864))


### Code Refactoring

* clean up code by adding missing line breaks and comments for clarity ([d8fc45d](https://github.com/xraph/farp/commit/d8fc45d6e2e76c48fb543158d677a2c766825c84))

## [1.0.2](https://github.com/xraph/farp/compare/v1.0.1...v1.0.2) (2025-12-08)


### Bug Fixes

* add Makefile for Go project management and update version comments ([29ac0eb](https://github.com/xraph/farp/commit/29ac0eb7bccf2a993111d7ffe16d29d4021cf19c))
* update contact email for security team in SECURITY.md ([c792678](https://github.com/xraph/farp/commit/c7926784681a87cc3c0f70f3584e1577cce66b03))

## [1.0.1](https://github.com/xraph/farp/compare/v1.0.0...v1.0.1) (2025-11-06)


### Bug Fixes

* correct author link in README ([923020a](https://github.com/xraph/farp/commit/923020a5479a4f2d14f95a3851d6723f0479bfe2))
* improve CI checks for TODOs and debug statements ([d54b7e0](https://github.com/xraph/farp/commit/d54b7e0da2b456d35ab77c690af6cb1cec825abd))
* update copyright and maintainership information ([589b0da](https://github.com/xraph/farp/commit/589b0da51a480bf0f1795abe2be15043d3b9ff5a))
* update README to correct FARP description formatting ([eadfb2f](https://github.com/xraph/farp/commit/eadfb2fbc1e76727286b07d2156e3081dd7b5e16))


### Documentation

* update README to include last updated date ([1f017ac](https://github.com/xraph/farp/commit/1f017ac17b8e3763ff16909deea3c6a174804f54))

## 1.0.0 (2025-11-05)


### Features

* add Apache License 2.0 to the project ([5b391f2](https://github.com/xraph/farp/commit/5b391f2db7db51187d3d35f1a7f051c59307a358))
* Add initial implementation of FARP protocol ([fc0162b](https://github.com/xraph/farp/commit/fc0162ba09a047b149df347b71d7af0693cca2e6))
* enhance base URL resolution in gateway client ([d7a6ecc](https://github.com/xraph/farp/commit/d7a6ecccd1817e193289bcfff39ff4752de822c2))
* enhance schema merging capabilities in AsyncAPI, OpenAPI, and oRPC providers ([e22c4ea](https://github.com/xraph/farp/commit/e22c4ea8cf0f1d76968f03ca6c75be705177cd9c))
* implement HTTP schema fetching in gateway client ([fdb3dfa](https://github.com/xraph/farp/commit/fdb3dfa42373e36a541f68bebe0e36e8e7c15087))
* Initialize FARP protocol with core components ([2148b74](https://github.com/xraph/farp/commit/2148b74009a67a5210bca5efe751aa22e49475a4))


### Bug Fixes

* improve CI checks for TODOs and debug statements ([b8ca709](https://github.com/xraph/farp/commit/b8ca70916aa9aed97586d1a83041f99acb584616))


### Documentation

* Update README with author information ([6cc17c2](https://github.com/xraph/farp/commit/6cc17c208c5938ef2adcb15be7ff9af8fda0d831))

## [1.0.1](https://github.com/xraph/farp/compare/v1.0.0...v1.0.1) (2025-11-05)


### Documentation

* Update README with author information ([6cc17c2](https://github.com/xraph/farp/commit/6cc17c208c5938ef2adcb15be7ff9af8fda0d831))

## 1.0.0 (2025-11-05)


### Features

* Add initial implementation of FARP protocol ([fc0162b](https://github.com/xraph/farp/commit/fc0162ba09a047b149df347b71d7af0693cca2e6))
* Initialize FARP protocol with core components ([2148b74](https://github.com/xraph/farp/commit/2148b74009a67a5210bca5efe751aa22e49475a4))

# Changelog

All notable changes to FARP will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/0.0.1/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.0.1] - 2025-11-01

### Added

- Core FARP protocol specification
- Schema provider interface
- Registry interface and in-memory implementation
- Multi-protocol support (OpenAPI, AsyncAPI, gRPC, GraphQL, oRPC, Thrift, Avro)
- Backend-agnostic discovery integration
- Gateway client library
- Comprehensive documentation
- Examples and integration tests
- Zero-config mDNS/Bonjour support
- Schema manifest validation
- Checksum-based schema verification
- Health and metrics endpoint registration

### Documentation

- Complete protocol specification
- Architecture documentation
- Provider implementation guide
- Gateway integration examples
- mDNS service type configuration guide

[0.0.1]: https://github.com/xraph/farp/releases/tag/v0.0.1
