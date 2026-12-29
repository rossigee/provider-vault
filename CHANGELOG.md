# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v0.3.13] - 2026-12-29

### Fixed
- `--max-reconcile-rate` now limits the rate of reconciles across all controllers. The global rate limiter was created but never applied, so the flag only set the number of concurrent reconciles per controller and polling could burst past the request limit of a proxy in front of Vault. The limiter allows bursts of 10 times the rate.

### Changed
- Install and example package pins now reference v0.3.13.

## [v0.3.12] - 2026-12-25

### Fixed
- Mount Observe treats Vault's tune-endpoint 400 `invalid request` for a missing mount as not-found so Create can run (#32).

### Changed
- Install and example package pins now reference v0.3.12.

## [v0.3.11] - 2026-12-25

### Fixed
- Vault request paths reject `..` segments so a crafted KV/mount path cannot traverse into `sys/*`.
- KVSecret data, Token client tokens, Certificate private keys, and PKIConfig private keys are no longer persisted in status; secret material is returned only via ConnectionDetails.

### Changed
- Built with Go 1.27.5 (previously 1.27.4).
- Bumped Go module dependencies. `crossplane-runtime/v2` remains on the rossigee fork `v2.5.0-dev-5`.
- Install and example package pins now reference v0.3.11.

## [v0.3.9] - 2026-11-12

### Changed
- Built with Go 1.27.4 (previously 1.27.3).

## [v0.3.5] - 2026-09-24

### Changed

- Refreshed the Crossplane APIs fork dependency to `v2.5.0-rc.0`.
- Hardened tag-only, xpkg-only release publishing for exact `vMAJOR.MINOR.PATCH` tags at the current `origin/master` commit.
- Publishes `linux_amd64` and `linux_arm64` xpkg artifacts, aliases the version as `latest`, and verifies matching digests and both platform manifests before creating the GitHub Release.
