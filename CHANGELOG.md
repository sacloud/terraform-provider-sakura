# Changelog

## [v3.18.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.18.0...v3.18.1) - 2026-12-28

### Other Changes
- ondemand_db: Add sunset schedule to the description by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/423

## [v3.18.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.17.0...v3.18.0) - 2026-12-25

### 🚀 New Features
- Add Database Suite MySQL resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/420
- Add Networking Suite SEG resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/421
### Other Changes
- enhanced_lb: Fix inconsistent error between [] and null by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/414
- Update sacloud-sdk-go to v0.10.1 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/418
- [chore] add mise.toml to lock tools by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/419

## [v3.17.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.16.1...v3.17.0) - 2026-12-14

### 🚀 New Features
- Add simple_ai resource / data sources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/413
### Other Changes
- getting rid of `common.Config` by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/392
- monitoring_suite: fix broken link in routing resources and unclear text by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/412

## [v3.16.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.16.0...v3.16.1) - 2026-12-07

### Other Changes
- Update sacloud-sdk-go to v0.9.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/401
- networking_suite: Add sakura_networking_suite_address resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/403
- server: Prefer resource zone for networking suite API. fix #399 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/407
- apprun_shared: improve ValidateConfig to support unknown values. fix #405 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/408
- docs: Update description and examples. ref #404 #406 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/409

## [v3.16.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.15.2...v3.16.0) - 2026-11-27

### 🚀 New Features
- server: Support Networking Suite's Subnet in network_interface by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/375
### Other Changes
- monitoring_suite: Support KMS in dedicated mode by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/393
- enhanced_lb: fix sakura_enhanced_lb_acme to keep monitoring suite setting by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/398
### 📦 Dependency Updates
- ci: bump actions/setup-go from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/397

## [v3.15.2](https://github.com/sacloud/terraform-provider-sakura/compare/v3.15.1...v3.15.2) - 2026-11-19

### Other Changes
- Update sacloud-sdk-go to v0.7.1 to fix simple_notification's tags issue by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/394

## [v3.15.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.15.0...v3.15.1) - 2026-11-17

### Other Changes
- Pass the profile directory override to service clients by @fujiwara in https://github.com/sacloud/terraform-provider-sakura/pull/389
- Update sacloud-sdk-go to v0.7.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/391
### 📦 Dependency Updates
- ci: bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/368

## [v3.15.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.14.4...v3.15.0) - 2026-11-13

### 🚀 New Features
- Update sacloud-sdk-go to v0.6.0 and update kms resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/388
### Other Changes
- go.mod: toolchain go1.27.3 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/374
- sacloud-sdk-go v0.3.0 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/365
- Use exsiting kms resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/382
- Update sacloud-sdk-go to v0.5.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/383
- enhanced_lb: Add write-only version to origin_guard.token. fix #380 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/386
- local_router: fix data source schema mismatch by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/387
### 📦 Dependency Updates
- ci: bump Songmu/tagpr from 1.21.1 to 1.21.4 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/379
- go: bump github.com/sacloud/autoscaler from 0.20.0 to 0.20.1 in the sacloud group across 1 directory by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/384
- ci: bump Songmu/tagpr from 1.21.4 to 1.22.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/385

## [v3.14.4](https://github.com/sacloud/terraform-provider-sakura/compare/v3.14.3...v3.14.4) - 2026-10-20

### Other Changes
- vpn_router: Support VPN Router v3 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/362
- Potential fix for code scanning alert no. 23: Workflow does not contain permissions by @tokuhirom in https://github.com/sacloud/terraform-provider-sakura/pull/363
- internet: Add warning about metadata update by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/367
- database: support connect attribute in backup v1 for postgresql 15 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/309
- Fix examples, resource name and attribute usage by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/369

## [v3.14.3](https://github.com/sacloud/terraform-provider-sakura/compare/v3.14.2...v3.14.3) - 2026-10-08

### Other Changes
- server: fix test. server resource now check script's id by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/355
- Add length validator to password attribute. fix #354 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/358
- vpn_router: fix potential cause of conversion error. fix #357 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/359
### 📦 Dependency Updates
- ci: bump Songmu/tagpr from 1.20.3 to 1.21.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/360

## [v3.14.2](https://github.com/sacloud/terraform-provider-sakura/compare/v3.14.1...v3.14.2) - 2026-09-29

### Other Changes
- tools: update go.mod and dependency by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/347
- vpn_router: Use types.List to support unknown state and fix missing users during import. fix #346 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/349
- Add UseStateForUnknown to Computed attributes and refactor some codes by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/350
- workflows: fix regression of workflows's CreatedAt by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/352
### 📦 Dependency Updates
- ci: bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/340

## [v3.14.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.14.0...v3.14.1) - 2026-09-17

### Other Changes
- vpn_router: standard plan doesn't support public_network_interface by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/344
- sakura_apprun_dedicated_version: support write-only environment variables by @DCS-koyano in https://github.com/sacloud/terraform-provider-sakura/pull/339

## [v3.14.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.13.0...v3.14.0) - 2026-09-14

### 🚀 New Features
- sacloud-sdk-go migration by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/243
### Other Changes
- docs: Update description and examples by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/337
- seg: Support SimpleAI and update example/test by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/341
- seg: Add sleep for stable setup by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/342
### 📦 Dependency Updates
- ci: bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/331
- go: bump github.com/sacloud/autoscaler from 0.19.5 to 0.20.0 in the sacloud group across 1 directory by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/336

## [v3.13.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.9...v3.13.0) - 2026-09-04

### 🚀 New Features
- Add Networking Suite resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/330
### Other Changes
- sakura_apprun_dedicated_version: sort environment variables by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/322
- monitoring_suite: update alert_rule's query description for newline handling by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/325
- enhanced_lb_acme: Support update action. also fix #305 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/315
- Update insufficient descriptions. Fix typo, add enums, etc by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/326
- nosql: Update database version to 4.1.11 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/332
- apprun_shared: Use sacloud-sdk-go/api/apprun and add secret support by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/329
- sakura_apprun_dedicated_version: need escape UUIDs by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/334
### 📦 Dependency Updates
- ci: bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/299
- ci: bump actions/checkout from 6.0.3 to 7.0.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/301
- go: bump github.com/stretchr/testify from 1.11.1 to 1.12.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/317
- go: bump github.com/jlaffaye/ftp from 0.2.2 to 0.2.4 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/327

## [v3.12.9](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.8...v3.12.9) - 2026-08-25

### Other Changes
- vpn_router: Remove planmodifier from updatable attributes and ... by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/319
- github: update release note categories by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/321
### 📦 Dependency Updates
- go: bump github.com/minio/minio-go/v7 from 7.2.1 to 7.3.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/316

## [v3.12.8](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.7...v3.12.8) - 2026-08-13

- remove: user count limit (max 100) on sakura_vpn_router by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/311
- Set null to public_network_interface.aliases to avoid conversion error. fix #306 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/310
- go: bump github.com/jlaffaye/ftp from 0.2.0 to 0.2.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/304
- go: bump github.com/hashicorp/terraform-plugin-log from 0.10.0 to 0.11.0 in the terraform group by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/307

## [v3.12.7](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.6...v3.12.7) - 2026-07-27

- workflows: fix workflows's update action. fix #291 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/295
- Use slash for import by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/297
- vpn_router: Remove default from firewall.logging attribute to avoid unexpected plan change by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/300
- Use router+switch instead of switch+router by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/302
- ci: bump Songmu/tagpr from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/298

## [v3.12.6](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.5...v3.12.6) - 2026-07-15

- Add default to optional/computed bool attribute by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/286
- iam: fix wrong description for sakura_iam_user.password_wo by @tokuhirom in https://github.com/sacloud/terraform-provider-sakura/pull/292
- object_storage: fix permission's import by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/290
- SEG: zone needed for import by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/289
- service_endpoint_gateway_api_go v0.2.0 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/285
- vpn_router: Use Set for firewall to fix unordered problem by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/293

## [v3.12.5](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.4...v3.12.5) - 2026-07-06

- test: remove access_level from container_registry tests by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/278
- monitoring_suite: use pre-created storage to reduce resource consumption in test by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/280
- monitoring_suite: Fix alert_rule resource and examples by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/282
- ci: Bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/281
- ci: Bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/283
- go: Bump github.com/minio/minio-go/v7 from 7.2.0 to 7.2.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/284

## [v3.12.4](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.3...v3.12.4) - 2026-06-25

- nosql: fix Read method for import by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/270
- docs: announce v2 end-of-maintenance and update migration notes by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/274
- monitoring_suite: fix import of alert resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/272
- apprun_dedicated: fix nil pointer panic by @DCS-koyano in https://github.com/sacloud/terraform-provider-sakura/pull/275
- go: Bump github.com/sacloud/iaas-api-go from 1.29.1 to 1.29.2 in the sacloud group by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/277

## [v3.12.3](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.2...v3.12.3) - 2026-06-22

- Use OndemandDB hostname from state in plan by @x-color in https://github.com/sacloud/terraform-provider-sakura/pull/267
- go: Bump github.com/sacloud/apprun-api-go from 0.8.1 to 0.8.2 in the sacloud group by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/268

## [v3.12.2](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.1...v3.12.2) - 2026-06-17

- fix(secret_manager): support composite ID for import and add tests by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/253
- fix(simple_monitor): fix nil panic on import and add import test verification by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/255
- Add terraform version notice and regenerate docs by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/260
- fix(webaccel): support import for webaccel bucket origin by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/262
- fix(vpn_router): set Version in updateState during Read/Import by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/257
- test: add import verification tests for v2-compatible resources by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/251
- update monitoring-suite-api-go to fix #261 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/263
- deprecate: mark container_registry access_level as deprecated by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/264
- ci: bump actions/checkout from 6.0.2 to 6.0.3 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/252
- ci: bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/250
- go: Bump the sacloud group across 1 directory with 5 updates by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/246

## [v3.12.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.12.0...v3.12.1) - 2026-06-08
- Update apprun_shared test by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/245
- Fix KMS resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/249
- go: bump github.com/minio/minio-go/v7 from 7.1.0 to 7.2.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/247

## [v3.12.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.11.0...v3.12.0) - 2026-06-01
- Support Service Principal Key KID by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/235
- docs: fix subcategories for AppRun dedicated LB resources by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/237
- fix: mark object_storage_permission access_key and secret_key as Sensitive by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/238
- object_storage: Fix access_key/secret_key handling of Permission and add test by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/239
- Sensitiveフィールドの扱いを改善 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/234
- fix: correct subscription destroy check in workflows tests by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/240
- object_storage: Automatic account creation when account not exist by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/241
- apprun-api-go v0.8.0 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/242
- go: bump github.com/sacloud/simple-notification-api-go from 0.3.0 to 0.3.1 in the sacloud group across 1 directory by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/244
- ci: bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/233

## [v3.11.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.10.0...v3.11.0) - 2026-05-25
- feat: add origin_guard and strict_rule to sakura_enhanced_lb by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/216
- ci: bump Songmu/tagpr from 1.18.2 to 1.19.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/228
- go: bump github.com/minio/minio-go/v7 from 7.0.100 to 7.1.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/222
- ci: bump goreleaser/goreleaser-action from 7.0.0 to 7.2.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/221
- go: bump github.com/hashicorp/terraform-plugin-testing from 1.15.0 to 1.16.0 in the terraform group across 1 directory by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/219
- fix: add missing OriginGuard/StrictRule in enhanced_lb_acme resource by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/232

## [v3.10.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.9.1...v3.10.0) - 2026-05-15
- test: update AppRun shared test container registry URLs by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/215
- Remove skip s3 checksum from templates guides by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/225
- feat(cdrom): add data source and resource by @tokuhirom in https://github.com/sacloud/terraform-provider-sakura/pull/214
- enhanced_lb: Remove wrong validation of health_check parameters by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/226
- Add webaccel by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/224
- cdrom: Fix icon id handling and update docs by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/227

## [v3.9.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.9.0...v3.9.1) - 2026-04-27
- chore: update iaas-service-go and tool dependencies, add tools to dependabot by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/208
- Remove S3 Checksum Skips by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/212
- Update IAM resource to support IAM API 1.3.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/211

## [v3.9.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.8.1...v3.9.0) - 2026-04-23
- doc: split document for contributors by @tokuhirom in https://github.com/sacloud/terraform-provider-sakura/pull/200
- container_registry: Remove readwrite usage from access_level by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/203
- go fmt もれ by @tokuhirom in https://github.com/sacloud/terraform-provider-sakura/pull/197
- [chore] fix lint by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/199
- monitoring_suite: Make retention_period_days configurable by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/205
- Add Service Endpoint Gateway by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/186
- test(security_control): improve test structure and environment variable naming by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/207
- ci: bump Songmu/tagpr from 1.17.1 to 1.18.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/204
- ci: bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/193
- go: bump github.com/minio/minio-go/v7 from 7.0.99 to 7.0.100 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/175
- go: bump github.com/sacloud/iam-api-go from 0.2.0 to 0.3.0 in the sacloud group across 1 directory by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/206
- ci: bump actions/setup-go from 6.1.0 to 6.4.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/170
- enhanced_db to ondemand_db by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/189

## [v3.8.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.8.0...v3.8.1) - 2026-04-14
- go: bump github.com/sacloud/workflows-api-go from 0.3.0 to 0.4.0 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/183
- CI: improvements by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/190
- go: bump the sacloud group across 1 directory with 6 updates by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/185
- Add Monitoring Suite Alert resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/187
- monitoring_suite: Make resource_id optional in routing resources. fix #188 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/192
- [CI] "no such file or directory" is UNIX by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/196
- Unify error check with saclient by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/195

## [v3.8.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.7.1...v3.8.0) - 2026-04-08
- モニタリングスイート　ストレージ/ルーティング追加 by @lvctr in https://github.com/sacloud/terraform-provider-sakura/pull/159
- monitoring_suite: Add Dashboard resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/172
- docs: Add guide for object storage and terraform backend by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/174
- apprun_shared: update apprun-api-go and add resource_id attribute by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/176
- docs: refine README description and format links by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/178
- feat: AppRun 専有型 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/168

## [v3.8.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.7.1...v3.8.0) - 2026-04-08
- モニタリングスイート　ストレージ/ルーティング追加 by @lvctr in https://github.com/sacloud/terraform-provider-sakura/pull/159
- monitoring_suite: Add Dashboard resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/172
- docs: Add guide for object storage and terraform backend by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/174
- apprun_shared: update apprun-api-go and add resource_id attribute by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/176
- docs: refine README description and format links by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/178
- feat: AppRun 専有型 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/168

## [v3.8.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.7.1...v3.8.0) - 2026-04-08
- モニタリングスイート　ストレージ/ルーティング追加 by @lvctr in https://github.com/sacloud/terraform-provider-sakura/pull/159
- monitoring_suite: Add Dashboard resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/172
- docs: Add guide for object storage and terraform backend by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/174
- apprun_shared: update apprun-api-go and add resource_id attribute by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/176
- docs: refine README description and format links by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/178
- feat: AppRun 専有型 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/168

## [v3.8.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.7.1...v3.8.0) - 2026-04-08
- モニタリングスイート　ストレージ/ルーティング追加 by @lvctr in https://github.com/sacloud/terraform-provider-sakura/pull/159
- monitoring_suite: Add Dashboard resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/172
- docs: Add guide for object storage and terraform backend by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/174
- apprun_shared: update apprun-api-go and add resource_id attribute by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/176
- docs: refine README description and format links by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/178
- feat: AppRun 専有型 by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/168

## [v3.7.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.7.0...v3.7.1) - 2026-03-27
- Update terraform related modules by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/164
- dependabot: Use groups for terraform and sacloud modules by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/166
- go: bump github.com/sacloud/saclient-go from 0.3.2 to 0.3.3 in the sacloud group by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/167

## [v3.7.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.6.0...v3.7.0) - 2026-03-17
- fix: corrected the description of source_id in the example by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/156
- docs: add import instructions for internet resource by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/160
- Use replica_password_wo instead of reading replication password from master database by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/155

## [v3.6.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.5.1...v3.6.0) - 2026-03-12
- nosql: Update version to 4.1.10 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/137
- ci: bump Songmu/tagpr from 1.11.1 to 1.17.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/129
- go: bump github.com/sacloud/dedicated-storage-api-go from 0.0.3 to 0.1.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/131
- Workflows課金プランのresource & data_sourceの追加 by @a2not in https://github.com/sacloud/terraform-provider-sakura/pull/124
- Update api clients to use saclient by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/140
- feat: add simple_notification group and destination by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/134
- Add addon by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/139
- EventBus SDK(eventbus-api-go)を更新しsaclient-goクライアントの利用に切り替え by @a2not in https://github.com/sacloud/terraform-provider-sakura/pull/142
- Update object storage by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/146
- simplemq-api-goのv0.5.0への更新 by @a2not in https://github.com/sacloud/terraform-provider-sakura/pull/150
- WorkflowとRevisionAliasのリソースとデータソースを追加 by @a2not in https://github.com/sacloud/terraform-provider-sakura/pull/151
- Add simple notification routing by @to-shoji in https://github.com/sacloud/terraform-provider-sakura/pull/143
- go: bump github.com/hashicorp/terraform-plugin-framework from 1.17.0 to 1.18.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/147
- ci: bump Songmu/tagpr from 1.17.0 to 1.17.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/145
- ci: bump actions/setup-go from 6.2.0 to 6.3.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/144
- ci: bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/130
- sacloud/iaas-service-go v1.22.3 by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/152
- ci: bump crazy-max/ghaction-import-gpg from 6.3.0 to 7.0.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/149
- Update cloudhsm-api-go and migrate CloudHSM client creation to saclient-go by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/153
- go: bump github.com/minio/minio-go/v7 from 7.0.98 to 7.0.99 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/154
- security_control_evaluation_rule: add support for object storage bucket encryption evaluation rule by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/148

## [v3.5.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.5.0...v3.5.1) - 2026-02-26
- Fix missing nil check by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/135

## [v3.5.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.4.0...v3.5.0) - 2026-02-24
- Add ipv4_ptr resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/122
- Add IAM resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/121
- iam: Add SAKURA_ENABLE_IAM_TEST to control IAM test run or not by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/127
- provider: Add endpoints envvar / profile support by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/128
- Unify profile handling in tests with saclient-go and fix config profile loading by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/132
- kms: Update kms-api-go to v0.4.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/133

## [v3.4.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.3.0...v3.4.0) - 2026-02-10
- sakura_enhanced_lb: add servers.tls_enabled field by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/112
- sakura_server: increase timeouts to 20 minutes by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/115
- sakura_dsr_lb: add retry and connect_timeout fields to vip.server by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/114
- sakura_nfs: improve error handling when plan is not found by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/117
- Add enhanced_db resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/118

## [v3.3.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.2.1...v3.3.0) - 2026-02-01
- Add auto_scale by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/101
- Add security_control resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/98
- go: bump github.com/sacloud/api-client-go from 0.3.4 to 0.3.5 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/106
- Update NoSQL resource parameters with PlanModifiers by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/107

## [v3.2.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.2.0...v3.2.1) - 2026-01-27
- go: bump github.com/sacloud/saclient-go from 0.2.5 to 0.2.7 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/99
- ci: bump Songmu/tagpr from 1.10.0 to 1.11.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/94
- go: bump github.com/sacloud/apprun-api-go from 0.5.0 to 0.6.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/72
- go: bump github.com/minio/minio-go/v7 from 7.0.97 to 7.0.98 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/86
- go: bump github.com/sacloud/iaas-service-go from 1.21.0 to 1.21.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/88
- ci: bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/97
- ci: bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/95
- Update code by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/103

## [v3.2.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.1.2...v3.2.0) - 2026-01-23
- Add apigw by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/92
- Add dsr_lb resources by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/93
- go: bump github.com/sacloud/kms-api-go from 0.3.0 to 0.3.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/74

## [v3.1.2](https://github.com/sacloud/terraform-provider-sakura/compare/v3.1.1...v3.1.2) - 2026-01-16
- provider: propagate extra settings to `theCLient` by @shyouhei in https://github.com/sacloud/terraform-provider-sakura/pull/83
- Run DedicatedStorage acceptance tests only when SAKURA_ENABLE_DEDICATED_STORAGE is set by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/84
- Fix acceptance tests and ELB schema by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/87
- test: fix enhanced LB data source acc test plan expectation by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/89
- secret_manager_secret: Support write-only value by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/91

## [v3.1.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.1.0...v3.1.1) - 2026-01-09
- Update CHANGES and add write-only password guide by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/80
- disk: don't set empty string because dedicated_storage_id is optional by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/82

## [v3.1.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.0.1...v3.1.0) - 2026-01-08
- Add auto_backup resource by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/77
- Support write-only password by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/75
- feat: sakura_dedicated_storage by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/78

## [v3.0.1](https://github.com/sacloud/terraform-provider-sakura/compare/v3.0.0...v3.0.1) - 2026-01-06
- Update README and CHANGES by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/63
- simple_mq: Fix description parameter handling by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/64
- Use tagpr for release by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/65
- feat: confidential vm by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/61
- Refactor Makefile targets and add generate-docs target by @yamamoto-febc in https://github.com/sacloud/terraform-provider-sakura/pull/67
- eventbus_process_configuration: accept unknown state for credentials to support 'variable' by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/76

## [v3.0.0](https://github.com/sacloud/terraform-provider-sakura/compare/v3.0.0-rc9...v3.0.0) - 2025-12-23
- go: bump github.com/sacloud/api-client-go from 0.3.3 to 0.3.4 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/60
- ci: bump actions/checkout from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/sacloud/terraform-provider-sakura/pull/47
- v3.0.0 by @repeatedly in https://github.com/sacloud/terraform-provider-sakura/pull/62
