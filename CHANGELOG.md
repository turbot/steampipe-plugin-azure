## [1.19.3] - 2026-12-16

### Security

- Fixed the `azure_key_vault_secret` and `azure_key_vault_certificate` tables to return no row for a `vault_name` that cannot be a Key Vault name, instead of sending a request, with its Key Vault token, to the host that name points at. (#1070)

### Bug fixes

- Fixed the Azure cost tables to refuse a `scope` qual outside the documented scope forms with an error naming them, instead of sending it to Azure and returning a confusing API error. (#1072)

## [1.19.2] - 2026-12-15

This release changes only internal code, with nothing a user sees.

## [1.19.1] - 2026-12-08

### Security

- Bump github.com/golang-jwt/jwt/v4 from 4.5.0 to 4.5.2 in the go_modules group across 1 directory. (#1032)

## v1.19.0 [2026-12-02]

_Deprecations_

- Deprecated the `azure_security_center_sub_assessment` table, as Microsoft retired the sub-assessments API on July 31, 2026. Queries against the table now return an error. Please use the [azure_security_center_assessment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_assessment) table instead, which returns Defender for Cloud's individual recommendations. The table will be removed in the next major version.

_What's new?_

- New tables added
  - [azure_app_service_function_app_slot](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_app_service_function_app_slot) ([#1031](https://github.com/turbot/steampipe-plugin-azure/pull/1031)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the `azure_policy_assignment`, `azure_policy_definition`, `azure_security_center_auto_provisioning`, `azure_security_center_automation`, `azure_security_center_jit_network_access_policy`, `azure_security_center_setting` and `azure_security_center_subscription_pricing` tables to return an error when an API call fails, such as for missing permissions or a subscription that can't be accessed, instead of returning zero rows. These errors can be ignored with the `ignore_error_codes` config argument. Getting a resource that does not exist still returns no rows. ([#1037](https://github.com/turbot/steampipe-plugin-azure/pull/1037)) (Thanks [@jangjaelee](https://github.com/jangjaelee) for the contribution!)
- Fixed the `azure_app_service_web_app_slot` table to return slots after the first page, to no longer return function app slots when getting a slot by name, and to return data in the `last_modified_time_utc` column. ([#1031](https://github.com/turbot/steampipe-plugin-azure/pull/1031)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)
- Fixed the `azure_app_service_function_app` table failing with a panic when a site has no `kind`. ([#1031](https://github.com/turbot/steampipe-plugin-azure/pull/1031)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

## v1.18.0 [2026-11-24]

_Enhancements_

- Added the `server_farm_id` column to the `azure_app_service_web_app` and `azure_app_service_function_app` tables. ([#1030](https://github.com/turbot/steampipe-plugin-azure/pull/1030)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the `azure_kubernetes_cluster` table to return an error when listing clusters fails, such as for authentication errors, missing permissions or throttling, instead of returning zero rows. ([#1034](https://github.com/turbot/steampipe-plugin-azure/pull/1034)) (Thanks [@jangjaelee](https://github.com/jangjaelee) for the contribution!)

## v1.17.1 [2026-11-13]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v6.2.1](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v621-2026-11-12), which lowers plugin memory use, with the query cache fixes for missing or duplicate rows from [v6.2.0](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v620-2026-11-11). ([#1029](https://github.com/turbot/steampipe-plugin-azure/pull/1029))
- Bumped `golang.org/x/crypto` from v0.52.0 to v0.57.0.
- Bumped `google.golang.org/grpc` from v1.79.3 to v1.83.2.
- Bumped `go.opentelemetry.io/otel/sdk` from v1.43.0 to v1.47.0.
- Bumped `github.com/go-jose/go-jose/v4` from v4.1.4 to v4.1.6.
- Bumped `github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream` from v1.7.8 to v1.7.27.
- Bumped `github.com/aws/aws-sdk-go-v2/service/s3` from v1.97.3 to v1.114.10.

## v1.17.0 [2026-11-04]

_Enhancements_

- Added `identity_principal_id` and `identity_tenant_id` columns to the `azure_cognitive_account` and `azure_machine_learning_workspace` tables. These expose the managed identity's principal and tenant IDs, which the `identity` column omits because the autorest SDK drops the read-only fields when serializing. ([#1024](https://github.com/turbot/steampipe-plugin-azure/pull/1024)) (Thanks [@cristianchiriac](https://github.com/cristianchiriac) for the contribution!)

_Bug fixes_

- Fixed the `azure_app_service_web_app` table to exclude all function app kinds, such as `functionapp,linux` and `functionapp,workflowapp` (Logic App Standard), which were previously returned alongside web apps. ([#1025](https://github.com/turbot/steampipe-plugin-azure/pull/1025)) (Thanks [@cristianchiriac](https://github.com/cristianchiriac) for the contribution!)

_Dependencies_

- Bumped `golang.org/x/crypto` from v0.50.0 to v0.52.0. ([#1008](https://github.com/turbot/steampipe-plugin-azure/pull/1008))

## v1.16.1 [2026-10-26]

_Enhancements_

- Updated the `docs/index.md` file to clarify that client certificate authentication requires a PKCS#12 (`.pfx`) file, and that files created with OpenSSL 3 must be exported with the `-legacy` flag.

_Bug fixes_

- Fixed client certificate authentication failing with `pkcs12: decryption password incorrect` for password-protected PKCS#12 (`.pfx`) certificates in some tables, as the `certificate_password` config argument and `AZURE_CERTIFICATE_PASSWORD` environment variable were being ignored. ([#1023](https://github.com/turbot/steampipe-plugin-azure/pull/1023)) (Thanks [@cristianchiriac](https://github.com/cristianchiriac) for the contribution!)

## v1.16.0 [2026-10-12]

_What's new?_

- New tables added
  - [azure_security_center_assessment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_assessment) ([#992](https://github.com/turbot/steampipe-plugin-azure/pull/992)) (Thanks [@dark-panda](https://github.com/dark-panda) for the contribution!)

## v1.15.0 [2026-09-16]

_What's new?_

- Added support for OIDC federated identity authentication via the new `federated_token` and `federated_token_file` connection arguments, along with the `AZURE_FEDERATED_TOKEN` and `AZURE_FEDERATED_TOKEN_FILE` environment variables. This enables authentication from CI/CD systems such as GitHub Actions and GitLab CI, and from AKS pods with workload identity enabled. For more information, please see [OIDC Federated Identity](https://hub.steampipe.io/plugins/turbot/azure#oidc-federated-identity-github-actions-gitlab-ci). ([#1013](https://github.com/turbot/steampipe-plugin-azure/pull/1013)) (Thanks [@jmapro](https://github.com/jmapro) for the contribution!)
- New tables added
  - [azure_container_app](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_container_app) ([#1018](https://github.com/turbot/steampipe-plugin-azure/pull/1018)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)
  - [azure_container_app_environment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_container_app_environment) ([#1018](https://github.com/turbot/steampipe-plugin-azure/pull/1018)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

## v1.14.1 [2026-09-14]

_Bug fixes_

- Fixed the Steampipe Anywhere Postgres FDW builds for Linux AMD64, which in v1.14.0 were linked against glibc 2.38 and failed to load on distributions with older glibc versions, such as Ubuntu 22.04 and Debian 12, with `version 'GLIBC_2.38' not found`. The Linux AMD64 Postgres FDW and SQLite extension artifacts are now built on Ubuntu 22.04. ([turbot/steampipe-workflows#110](https://github.com/turbot/steampipe-workflows/pull/110))

## v1.14.0 [2026-09-14]

_What's new?_

- New tables added
  - [azure_reservations_reservation](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_reservations_reservation) ([#985](https://github.com/turbot/steampipe-plugin-azure/pull/985)) (Thanks [@jmapro](https://github.com/jmapro) for the contribution!)
  - [azure_reservations_reservation_order](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_reservations_reservation_order) ([#985](https://github.com/turbot/steampipe-plugin-azure/pull/985)) (Thanks [@jmapro](https://github.com/jmapro) for the contribution!)

_Bug fixes_

- Fixed the `azure_postgresql_flexible_server` table to skip the `flexible_server_configurations` hydrate call when the server is in the `Stopping`, `Stopped`, or `Updating` state, since Azure rejects the call with a `ServerStoppedError` in those states. ([#1015](https://github.com/turbot/steampipe-plugin-azure/pull/1015)) (Thanks [@hakuno](https://github.com/hakuno) for the contribution!)

## v1.13.0 [2026-07-28]

_What's new?_

- New tables added
  - [azure_cdn_frontdoor_custom_domain](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cdn_frontdoor_custom_domain) ([#1005](https://github.com/turbot/steampipe-plugin-azure/pull/1005)) (Thanks [@Shr3ps](https://github.com/Shr3ps) for the contribution!)
  - [azure_resource_graph](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_resource_graph) ([#988](https://github.com/turbot/steampipe-plugin-azure/pull/988)) (Thanks [@jmapro](https://github.com/jmapro) for the contribution!)

_Enhancements_

- Added a default rate limiter for the `azure_storage_share_file` table to avoid ARM 429 throttling errors. ([#1007](https://github.com/turbot/steampipe-plugin-azure/pull/1007)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the `retention_policy_property` and `transparent_data_encryption` columns in `azure_sql_database` table to correctly return data instead of `null`.

_Dependencies_

- Recompiled plugin with steampipe-plugin-sdk v6.0.0 and Go v1.26.0.
- Bumped `github.com/Azure/azure-sdk-for-go/sdk/azcore` from v1.21.0 to v1.21.1. ([#1000](https://github.com/turbot/steampipe-plugin-azure/pull/1000))
- Bumped `github.com/Azure/azure-storage-blob-go` from v0.12.0 to v0.15.0. ([#998](https://github.com/turbot/steampipe-plugin-azure/pull/998))
- Bumped `github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/mysql/armmysqlflexibleservers/v2` from v2.0.0-beta.3 to v2.0.0-beta.5. ([#989](https://github.com/turbot/steampipe-plugin-azure/pull/989))
- Bumped `github.com/turbot/go-kit` from v1.1.0 to v1.3.1. ([#990](https://github.com/turbot/steampipe-plugin-azure/pull/990))
- Bumped `github.com/hashicorp/go-getter` from v1.7.9 to v1.8.6. ([#984](https://github.com/turbot/steampipe-plugin-azure/pull/984))
- Bumped `go.opentelemetry.io/otel/sdk` from v1.26.0 to v1.43.0. ([#983](https://github.com/turbot/steampipe-plugin-azure/pull/983))
- Bumped `github.com/go-jose/go-jose/v4` from v4.1.3 to v4.1.4. ([#993](https://github.com/turbot/steampipe-plugin-azure/pull/993))
- Bumped `github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream` from v1.7.7 to v1.7.8. ([#994](https://github.com/turbot/steampipe-plugin-azure/pull/994))
- Bumped `github.com/aws/aws-sdk-go-v2/service/s3` from v1.97.1 to v1.97.3.
- Bumped `lodash` from v4.17.21 to v4.18.1 in `/azure-test`. ([#982](https://github.com/turbot/steampipe-plugin-azure/pull/982))
- Bumped `diff` from v4.0.2 to v4.0.4 in `/azure-test`. ([#980](https://github.com/turbot/steampipe-plugin-azure/pull/980))
- Bumped `picomatch` from v2.3.1 to v2.3.2 in `/azure-test`. ([#979](https://github.com/turbot/steampipe-plugin-azure/pull/979))

## v1.12.0 [2025-12-05]

_Enhancements_

- Added `CreationTime` details to the `access_keys` column in `azure_storage_account` table. ([#965](https://github.com/turbot/steampipe-plugin-azure/pull/965))

## v1.11.0 [2025-11-19]

_Enhancements_

- Added the column `subscription_policy` to `azure_tenant` table. ([#957](https://github.com/turbot/steampipe-plugin-azure/pull/957))
- Added the columns `public_network_access` and `required_nsg_rules` to `azure_databricks_workspace` table. ([#961](https://github.com/turbot/steampipe-plugin-azure/pull/961))

## v1.10.0 [2025-10-23]

_Enhancements_

- Added the column `dhcp_options` to `azure_virtual_network` table. ([#959](https://github.com/turbot/steampipe-plugin-azure/pull/959)) (Thanks [@manzomanze](https://github.com/manzomanze) for the contribution!)

_Bug fixes_

- Fixed the `legacy_usage_detail` column in `azure_consumption_usage` table which now correctly returns the `MeterDetails` metadata instead of `null`. ([#953](https://github.com/turbot/steampipe-plugin-azure/pull/953))

## v1.9.0 [2025-10-16]

_What's new?_

- New tables added: ([#950](https://github.com/turbot/steampipe-plugin-azure/pull/950))
  - [azure_cost_forecast_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_forecast_daily)
  - [azure_cost_forecast_monthly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_forecast_monthly)

## v1.8.1 [2025-10-13]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.13.1](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v5131-2025-09-25) that addresses critical and high vulnerabilities in dependent packages. ([#951](https://github.com/turbot/steampipe-plugin-azure/pull/951))

## v1.8.0 [2025-09-19]

_Enhancements_

- Added column `support_plan` to the `azure_kubernetes_cluster` table. ([#944](https://github.com/turbot/steampipe-plugin-azure/pull/944)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the common `subscription_id` column across all Azure tables to always fetch the value from the API, ensuring consistency and avoiding mismatches with subscription IDs set via connection config arguments or environment variables. ([#948](https://github.com/turbot/steampipe-plugin-azure/pull/948))

## v1.7.0 [2025-09-04]

_What's new?_

- New tables added: ([#923](https://github.com/turbot/steampipe-plugin-azure/pull/923))
  - [azure_cost_by_resource_group_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_by_resource_group_daily)
  - [azure_cost_by_resource_group_monthly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_by_resource_group_daily)
  - [azure_cost_by_service_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_by_service_daily)
  - [azure_cost_by_service_monthly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_by_service_monthly)
  - [azure_cost_usage](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cost_usage)

_Enhancements_

- Added default rate limiter configuration for the following tables: ([#942](https://github.com/turbot/steampipe-plugin-azure/pull/942))
  - `azure_compute_virtual_machine`
  - `azure_key_vault_key`
  - `azure_key_vault_secret`
  - `azure_monitor_activity_log`
  - `azure_resource_group`
  - `azure_storage_account`
  - `azure_storage_blob`
  - `azure_subscription`

## v1.6.0 [2025-08-06]

_Enhancements_

- Added `diagnostic_settings` column to the `azure_databricks_workspace` table. ([#930](https://github.com/turbot/steampipe-plugin-azure/pull/930))
- Added `file_services` column to the `azure_storage_account` table. ([#933](https://github.com/turbot/steampipe-plugin-azure/pull/933))
- Added `rotation_policy` column to the `azure_key_vault_key` table. ([#931](https://github.com/turbot/steampipe-plugin-azure/pull/931))

## v1.5.1 [2025-08-01]

_Bug fixes_

- Fixed the `azure_network_watcher_flow_log` table to correctly return data instead of an error. ([#926](https://github.com/turbot/steampipe-plugin-azure/pull/926))

## v1.5.0 [2025-08-01]

_Deprecations_

- The following columns of the `azure_security_center_contact` have now been deprecated due to the lack of API support:
  - `alert_notifications`
  - `alerts_to_admins`
  
_What's new?_

- New tables added
  - [azure_network_profile](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_network_profile) ([#892](https://github.com/turbot/steampipe-plugin-azure/pull/892))

_Enhancements_

- Added [rate-limiter tags](https://steampipe.io/docs/guides/limiter#concurrency--rate-limiting) to all tables which can be used to smooth request rates and limit the number of parallel requests to avoid hitting API rate limits. ([#904](https://github.com/turbot/steampipe-plugin-azure/pull/904))
- Added `diagnostic_settings` column to `azure_app_service_web_app` table. ([#921](https://github.com/turbot/steampipe-plugin-azure/pull/921))
- Added `default_blob_diagnostic_settings`, `default_file_diagnostic_settings`, `default_table_diagnostic_settings` and `default_queue_diagnostic_settings` columns to `azure_storage_account` table. ([#918](https://github.com/turbot/steampipe-plugin-azure/pull/918))
- Added `key_policy` column to `azure_storage_account` table. ([#922](https://github.com/turbot/steampipe-plugin-azure/pull/922))

_Bug fixes_

- Fixed the `azure_storage_account` table to correctly handle the `no such host error for premium type storage account`. ([#922](https://github.com/turbot/steampipe-plugin-azure/pull/922))
- Fixed the `diagnostic_settings` column in `azure_key_vault` table to correctly return data instead of null. ([#915](https://github.com/turbot/steampipe-plugin-azure/pull/915))
- Fixed `azure_data_protection_backup_vault` and `azure_security_center_contact` tables to correctly return data instead of an error. ([#917](https://github.com/turbot/steampipe-plugin-azure/pull/917))
- Fixed the `azure_security_center_contact` table to correctly return data instead of null. ([#902](https://github.com/turbot/steampipe-plugin-azure/pull/902))

_Dependencies_

- Recompiled plugin with Go version `1.24`. ([#912](https://github.com/turbot/steampipe-plugin-azure/pull/912))
- Recompiled plugin with [steampipe-plugin-sdk v5.13.0](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v5130-2025-07-21) that addresses critical and high vulnerabilities in dependent packages. ([#912](https://github.com/turbot/steampipe-plugin-azure/pull/912))

## v1.4.0 [2025-05-09]

_Enhancements_

- Added `allow_cross_tenant_replication`, `default_to_oauth_authentication`, `sas_expiration_period`, `sas_expiration_action`, `is_local_user_enabled`, `routing_preference_routing_choice`, `routing_preference_publish_microsoft_endpoints`, `routing_preference_publish_internet_endpoints` columns to the `azure_storage_account` table. ([#891](https://github.com/turbot/steampipe-plugin-azure/pull/891))
- Added `allow_shared_key_access` column to the `azure_storage_account` table. ([#889](https://github.com/turbot/steampipe-plugin-azure/pull/889))

## v1.3.0 [2025-04-14]

_Enhancements_

- Added `folder` metadata to the documentation of all the Azure tables for improved organization on the Steampipe Hub. ([#884](https://github.com/turbot/steampipe-plugin-azure/pull/884))

_Bug fixes_

- Fixed the value of the `subscription_id` column being overwritten with the default from Azure CLI when using CLI authentication. ([#881](https://github.com/turbot/steampipe-plugin-azure/pull/881)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.11.5](https://github.com/turbot/steampipe-plugin-sdk/releases/tag/v5.11.5) ([#882](https://github.com/turbot/steampipe-plugin-azure/pull/882))

## v1.2.0 [2025-03-07]

_What's new?_

- Added optional config arguments `max_error_retry_attempts` and `min_error_retry_delay` to allow customization of the error retry timings. For more information please see [Azure plugin configuration](https://hub.steampipe.io/plugins/turbot/azure#configuration). ([#873](https://github.com/turbot/steampipe-plugin-azure/pull/873))

_Bug fixes_

- Fixed the `scope` column of the `azure_role_assignment` table to correctly return data instead of `nil`. ([#868](https://github.com/turbot/steampipe-plugin-azure/pull/868))

_Dependencies_

- Recompiled plugin with Go version `1.23.1`.
- Recompiled plugin with [steampipe-plugin-sdk v5.11.3](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v5113-2025-02-11) that addresses critical and high vulnerabilities in dependent packages.

## v1.1.1 [2025-02-06]

_Bug fixes_

- Fixed the `azure_mysql_flexible_server` table to return an empty row instead of an error when the server is in the `stopped` state. ([#860](https://github.com/turbot/steampipe-plugin-azure/pull/860))
- Fixed the `azure_compute_availability_set` table to correctly return data for the `virtual_machines` column instead of `null`. ([#856](https://github.com/turbot/steampipe-plugin-azure/pull/856))
- Refactored the `azure_storage_blob` table to resolve memory usage issues occurring due to large instances of storage blobs. ([#855](https://github.com/turbot/steampipe-plugin-azure/pull/855))

## v1.1.0 [2024-11-02]

_What's new?_

- New tables added
  - [azure_compute_virtual_machine_size](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_size) ([#841](https://github.com/turbot/steampipe-plugin-azure/pull/841))

_Enhancements_

- Added `firewall_rules` column to the `azure_postgresql_flexible_server` table. ([#852](https://github.com/turbot/steampipe-plugin-azure/pull/852))

## v1.0.0 [2024-10-22]

There are no significant changes in this plugin version; it has been released to align with [Steampipe's v1.0.0](https://steampipe.io/changelog/steampipe-cli-v1-0-0) release. This plugin adheres to [semantic versioning](https://semver.org/#semantic-versioning-specification-semver), ensuring backward compatibility within each major version.

_Breaking changes_

- Removed the deprecated azure_ad_group, azure_ad_user and azure_ad_service_principal tables. ([#849](https://github.com/turbot/steampipe-plugin-azure/pull/849))

## v0.66.0 [2024-09-28]

_Enhancements_

- Added `data_access_auth_mode` and `public_network_access` columns to the `azure_compute_disk` table. ([#844](https://github.com/turbot/steampipe-plugin-azure/pull/844))
- Added `zone_redundant`, `geo_region`, `elastic_scale_enabled`, `worker_tier_name`, `target_worker_count`, and `target_worker_size_id` columns to the `azure_app_service_plan` table. ([#842](https://github.com/turbot/steampipe-plugin-azure/pull/842))
- Added `virtual_machine_scale_set` and `orchestration_mode` columns to `azure_compute_virtual_machine` and `azure_compute_virtual_machine_scale_set` tables respectively. ([#829](https://github.com/turbot/steampipe-plugin-azure/pull/829)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the `power_state` column of `azure_compute_virtual_machine_scale_set_vm` table to correctly return data instead of an error for Virtual Machines running in flexible orchestration mode. ([#829](https://github.com/turbot/steampipe-plugin-azure/pull/829)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

## v0.65.0 [2024-09-03]

_What's new?_

- New tables added
  - [azure_key_vault_certificate](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_certificate) ([#698](https://github.com/turbot/steampipe-plugin-azure/pull/698))
  - [azure_web_application_firewall_policy](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_web_application_firewall_policy) ([#834](https://github.com/turbot/steampipe-plugin-azure/pull/834))

_Enhancements_

- Added `time_created` column to the `azure_compute_virtual_machine` table. ([#831](https://github.com/turbot/steampipe-plugin-azure/pull/831))
- Added `ip_configuration`, `linked_public_ip_address`, `nat_gateway` and `service_public_ip_address` columns to the `azure_public_ip` table. ([#836](https://github.com/turbot/steampipe-plugin-azure/pull/836))
- Added 20 new columns to the `azure_postgresql_flexible_server` table. ([#824](https://github.com/turbot/steampipe-plugin-azure/pull/824))

_Bug fixes_

- Fixed the `ip_configurations` column of the `azure_subnet` table to correctly return data instead of `null`. ([#822](https://github.com/turbot/steampipe-plugin-azure/pull/822))
- Fixed the  `web_application_firewall_configuration` column of `azure_application_gateway` table to correctly return data instead of `null`. ([#835](https://github.com/turbot/steampipe-plugin-azure/pull/835))

_Dependencies_

- Recompiled plugin with Go version `1.22`. ([#832](https://github.com/turbot/steampipe-plugin-azure/pull/832))
- Recompiled plugin with [steampipe-plugin-sdk v5.10.4](https://github.com/turbot/steampipe-plugin-sdk/blob/develop/CHANGELOG.md#v5104-2024-08-29) that fixes logging in the plugin export tools.
- Updated the `azure_mysql_flexible_server` and `azure_postgresql_flexible_server` tables to use the new Azure ARM Go package. ([#820](https://github.com/turbot/steampipe-plugin-azure/pull/820))

## v0.64.0 [2023-08-07]

_Enhancements_

- Added `Reader` and `Data Access` role assignment information to the `docs/index.md` file. ([#811](https://github.com/turbot/steampipe-plugin-azure/pull/811))

_Bug fixes_

- Fixed the `azure_compute_virtual_machine` table to correctly populate the `guest_configuration_assignments` column across all `Azure` environments. ([#816](https://github.com/turbot/steampipe-plugin-azure/pull/816))
- Fixed the `azure_role_assignment` table to correctly return the result while using any mode of plugin authentication. ([#809](https://github.com/turbot/steampipe-plugin-azure/pull/809))
- Fixed the paging issue in the `azure_monitor_activity_log_event` table. ([#810](https://github.com/turbot/steampipe-plugin-azure/pull/810))

## v0.63.0 [2024-07-22]

_What's new?_

- New tables added
  - [azure_resource](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_resource) ([#803](https://github.com/turbot/steampipe-plugin-azure/pull/803))

_Bug fixes_

- Fixed the `power_state` column of the `azure_compute_virtual_machine` table to correctly return data instead of a `nil pointer dereference` error. ([#804](https://github.com/turbot/steampipe-plugin-azure/pull/804))

## v0.62.0 [2024-07-12]


- Added column `power_state` to the `azure_compute_virtual_machine_scale_set_vm` table. ([#800](https://github.com/turbot/steampipe-plugin-azure/pull/800)) (Thanks [@pdepdecatcat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed the `azure_log_alert` table to correctly return values for `scopes`, `actions`, `description`, `enabled` and `condition` columns instead of `null`. ([#796](https://github.com/turbot/steampipe-plugin-azure/pull/796))

## v0.61.0 [2024-07-04]

_Enhancements_

- Added column `public_network_access` to the `azure_storage_account` table. ([#794](https://github.com/turbot/steampipe-plugin-azure/pull/794))

_Bug fixes_

- Fixed the export tool of the plugin to return a non-zero error code instead of 0 whenever an error occurred. ([#79](https://github.com/turbot/steampipe-export/pull/79))

## v0.60.0 [2024-07-01]

_Bug fixes_

- Reverted the Export CLI behaviour to return `<nil>` for `null` values instead of `empty`. ([#77](https://github.com/turbot/steampipe-export/issues/77))

## v0.59.0 [2024-06-21]

_What's new?_

- New tables added
  - [azure_data_protection_backup_job](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_protection_backup_job) ([#786](https://github.com/turbot/steampipe-plugin-azure/pull/786))
  - [azure_lighthouse_assignment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lighthouse_assignment) ([#785](https://github.com/turbot/steampipe-plugin-azure/pull/785))
  - [azure_lighthouse_definition](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lighthouse_definition) ([#785](https://github.com/turbot/steampipe-plugin-azure/pull/785))

_Enhancements_

- Added column `tags` to the `azure_subscription` table. ([#784](https://github.com/turbot/steampipe-plugin-azure/pull/784))
- Added the following columns to the `azure_network_interface` table: ([#779](https://github.com/turbot/steampipe-plugin-azure/pull/779))
  - `auxiliary_mode`
  - `disable_tcp_state_tracking`
  - `dscp_configuration`
  - `migration_phase`
  - `nic_type`
  - `private_endpoint`
  - `private_link_service`
  - `vnet_encryption_supported`
  - `workload_type`

## v0.58.0 [2024-06-15]

_What's new?_

- New tables added
  - [azure_cdn_frontdoor_profile](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cdn_frontdoor_profile) ([#777](https://github.com/turbot/steampipe-plugin-azure/pull/777))
  - [azure_data_protection_backup_vault](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_protection_backup_vault) ([#776](https://github.com/turbot/steampipe-plugin-azure/pull/776))
  - [azure_log_analytics_workspace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_log_analytics_workspace) ([#767](https://github.com/turbot/steampipe-plugin-azure/pull/767))
  - [azure_private_endpoint](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_private_endpoint) ([#775](https://github.com/turbot/steampipe-plugin-azure/pull/775))

_Bug fixes_

- Fixed the `public_network_access_for_ingestion` and the `public_network_access_for_query` columns of `azure_application_insight` table to be of `String` data type instead of `JSON` data type. ([#769](https://github.com/turbot/steampipe-plugin-azure/pull/769))
- Fixed the `azure_role_assignment` table to correctly return values for `principal_id` and `principal_type` columns instead of `null`. ([#763](https://github.com/turbot/steampipe-plugin-azure/pull/763))
- Fixed the `web_application_firewall_configuration` of `azure_application_gateway` table to correctly return data instead of `null`. ([#770](https://github.com/turbot/steampipe-plugin-azure/pull/770))

## v0.57.0 [2024-05-13]

_Enhancements_

- The Plugin and the Steampipe Anywhere binaries are now built with the `netgo` package. ([#756](https://github.com/turbot/steampipe-plugin-azure/pull/756))

_Bug fixes_

- Fixed the `server_properties` column in the `azure_postgresql_flexible_server` table to correctly return data instead of `nil`. ([#754](https://github.com/turbot/steampipe-plugin-azure/pull/754))

_Dependencies_

- Recompiled plugin with [azure-sdk-for-go v68.0.0+incompatible](https://github.com/Azure/azure-sdk-for-go/releases/tag/v68.0.0). ([#747](https://github.com/turbot/steampipe-plugin-azure/pull/747))
- Recompiled plugin with [steampipe-plugin-sdk v5.10.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v5101-2024-05-09) which ensures that `QueryData` passed to `ConnectionKeyColumns` value callback is populated with `ConnectionManager`. ([#755](https://github.com/turbot/steampipe-plugin-azure/pull/755))

## v0.56.0 [2024-04-30]

_What's new?_

- New tables added
  - [azure_backup_policy](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_backup_policy) ([#739](https://github.com/turbot/steampipe-plugin-azure/pull/739))

_Enhancements_

- The `subscription_id` column has now been assigned as a connection key column across all the tables which facilitates more precise and efficient querying across multiple Azure subscriptions. ([#740](https://github.com/turbot/steampipe-plugin-azure/pull/740))
- Added the `version` flag to the plugin's Export tool. ([#65](https://github.com/turbot/steampipe-export/pull/65))

_Bug fixes_

- Fixed the plugin's Postgres FDW Extension crash [issue](https://github.com/turbot/steampipe-postgres-fdw/issues/434).

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.10.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v5100-2024-04-10) that adds support for connection key columns. ([#745](https://github.com/turbot/steampipe-plugin-azure/pull/745))

## v0.55.0 [2024-03-22]

_What's new?_

- New tables added
  - [azure_compute_virtual_machine_metric_available_memory](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_available_memory) ([#729](https://github.com/turbot/steampipe-plugin-azure/pull/729))
  - [azure_compute_virtual_machine_metric_available_memory_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_available_memory_daily) ([#729](https://github.com/turbot/steampipe-plugin-azure/pull/729))
  - [azure_compute_virtual_machine_metric_available_memory_hourly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_available_memory_hourly) ([#729](https://github.com/turbot/steampipe-plugin-azure/pull/729))

_Enhancements_

- Added the `access_keys` column to `azure_storage_account` table. ([#730](https://github.com/turbot/steampipe-plugin-azure/pull/730))
- Added the `disable_local_auth` column to `azure_cosmosdb_account` table. ([#736](https://github.com/turbot/steampipe-plugin-azure/pull/736))

## v0.54.0 [2024-02-02]

_What's new?_

- New tables added
  - [azure_api_management_backend](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_api_management_backend) ([#689](https://github.com/turbot/steampipe-plugin-azure/pull/689))
  - [azure_consumption_usage](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_consumption_usage) ([#721](https://github.com/turbot/steampipe-plugin-azure/pull/721))
  - [azure_monitor_log_profile](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_monitor_log_profile) ([#717](https://github.com/turbot/steampipe-plugin-azure/pull/717))

_Enhancements_

- Added the `authorization_rules` column to `azure_servicebus_namespace` table. ([#719](https://github.com/turbot/steampipe-plugin-azure/pull/719))

## v0.53.0 [2024-01-22]

_Enhancements_

- Added the `audit_policy` column to `azure_sql_database` and `azure_sql_server` tables. ([#711](https://github.com/turbot/steampipe-plugin-azure/pull/711))
- Added the `webhooks` column to `azure_container_registry` table. ([#710](https://github.com/turbot/steampipe-plugin-azure/pull/710))
- Added the `disable_local_auth` and `status` columns to `azure_servicebus_namespace` table. ([#715](https://github.com/turbot/steampipe-plugin-azure/pull/715))

_Bug fixes_

- Fixed the `azure_key_vault_secret` table to correctly return data when keyvault name is in camel-case. ([#638](https://github.com/turbot/steampipe-plugin-azure/pull/638))

## v0.52.0 [2023-12-12]

_What's new?_

- The plugin can now be downloaded and used with the [Steampipe CLI](https://steampipe.io/install/steampipe.sh), as a [Postgres FDW](https://steampipe.io/install/postgres.sh), as a [SQLite extension](https://steampipe.io/install/sqlite.sh) and as a standalone [exporter](https://steampipe.io/install/export.sh).
- The table docs have been updated to provide corresponding example queries for Postgres FDW and SQLite extension.
- Docs license updated to match Steampipe [CC BY-NC-ND license](https://github.com/turbot/steampipe-plugin-azure/blob/main/docs/LICENSE).

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.8.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v580-2023-12-11) that includes plugin server enacapsulation for in-process and GRPC usage, adding Steampipe Plugin SDK version to `_ctx` column, and fixing connection and potential divide-by-zero bugs. ([#699](https://github.com/turbot/steampipe-plugin-azure/pull/699))

## v0.51.0 [2023-11-02]

_What's new?_

- New tables added
  - [azure_alert_management](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_alert_management) ([#685](https://github.com/turbot/steampipe-plugin-azure/pull/685))
  - [azure_databricks_workspace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_databricks_workspace) ([#692](https://github.com/turbot/steampipe-plugin-azure/pull/692))
  - [azure_monitor_activity_log_event](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_monitor_activity_log_event) ([#684](https://github.com/turbot/steampipe-plugin-azure/pull/684))
  - [azure_recovery_services_backup_job](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_recovery_services_backup_job) ([#681](https://github.com/turbot/steampipe-plugin-azure/pull/681))

## v0.50.1 [2023-10-04]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.6.2](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v562-2023-10-03) which prevents nil pointer reference errors for implicit hydrate configs. ([#679](https://github.com/turbot/steampipe-plugin-azure/pull/679))

## v0.50.0 [2023-10-02]

_Dependencies_

- Upgraded to [steampipe-plugin-sdk v5.6.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v561-2023-09-29) with support for rate limiters. ([#676](https://github.com/turbot/steampipe-plugin-azure/pull/676))
- Recompiled plugin with Go version `1.21`. ([#676](https://github.com/turbot/steampipe-plugin-azure/pull/676))

## v0.49.0 [2023-08-31]

_What's new?_

- New tables added
  - [azure_postgresql_flexible_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_postgresql_flexible_server) ([#659](https://github.com/turbot/steampipe-plugin-azure/pull/659))

## v0.48.0 [2023-08-24]

_Enhancements_

- Added the `server_security_alert_policy` column to `azure_mysql_server` table. ([#656](https://github.com/turbot/steampipe-plugin-azure/pull/656))
- Added the `storage_info_value` column to `azure_app_service_web_app` table. ([#657](https://github.com/turbot/steampipe-plugin-azure/pull/657))

_Bug fixes_

- Fixed the `disable_local_auth` column in `azure_eventgrid_domain` table to correctly return data instead of `null`. ([#658](https://github.com/turbot/steampipe-plugin-azure/pull/658))

## v0.47.0 [2023-08-17]

_Enhancements_

- Added the `server_security_alert_policy` column to `azure_postgresql_server` table. ([#651](https://github.com/turbot/steampipe-plugin-azure/pull/651))
- Added the `identity` column to `azure_kusto_cluster` table. ([#652](https://github.com/turbot/steampipe-plugin-azure/pull/652))
- Added the `site_config_resource` column to `azure_app_service_web_app_slot` table. ([#653](https://github.com/turbot/steampipe-plugin-azure/pull/653))

_Bug fixes_

- Fixed the `GetConfig` of `azure_app_service_web_app_slot` table to correctly return data instead of an empty row. ([#654](https://github.com/turbot/steampipe-plugin-azure/pull/654))

## v0.46.0 [2023-07-19]

_What's new?_

- New tables added
  - [azure_container_group](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_container_group) ([#634](https://github.com/turbot/steampipe-plugin-azure/pull/634))

## v0.45.1 [2023-07-14]

_Bug fixes_

- Fixed the `private_endpoint_connections` column of the `azure_mariadb_server` table to correctly return data instead of null. ([#631](https://github.com/turbot/steampipe-plugin-azure/pull/631))

## v0.45.0 [2023-07-06]

_What's new?_

- New tables added
  - [azure_kubernetes_service_version](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_kubernetes_service_version) ([#623](https://github.com/turbot/steampipe-plugin-azure/pull/623))

## v0.44.0 [2023-06-20]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.5.0](https://github.com/turbot/steampipe-plugin-sdk/blob/v5.5.0/CHANGELOG.md#v550-2023-06-16) which significantly reduces API calls and boosts query performance, resulting in faster data retrieval. ([#619](https://github.com/turbot/steampipe-plugin-azure/pull/619))

## v0.43.0 [2023-05-30]

_Enhancements_

- Added columns `table_logging_delete`, `table_logging_read`, `table_logging_retention_policy`, `table_logging_version`, `table_logging_write`, and `table_properties` to `azure_storage_account` table. ([#614](https://github.com/turbot/steampipe-plugin-azure/pull/614))

## v0.42.0 [2023-05-11]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.4.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v541-2023-05-05) which fixes increased plugin initialization time due to multiple connections causing the schema to be loaded repeatedly. ([#604](https://github.com/turbot/steampipe-plugin-azure/pull/604))

## v0.41.1 [2023-05-04]

_Bug fixes_

- Fixed the `intrusion_detection_mode` column of `azure_firewall_policy table` to correctly return data instead of `null`. ([#609](https://github.com/turbot/steampipe-plugin-azure/pull/609))

## v0.41.0 [2023-04-21]

_Enhancements_

- Added columns `status_of_primary` and `status_of_secondary` to `azure_storage_account` table. ([#605](https://github.com/turbot/steampipe-plugin-azure/pull/605)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

## v0.40.1 [2023-04-05]

_Bug fixes_

- Fixed the `throughput_settings` column of `azure_cosmosdb_mongo_collection` and `azure_cosmosdb_mongo_database` tables to correctly return data instead of an error, when default throughput setting is used for databases or collections. ([#602](https://github.com/turbot/steampipe-plugin-azure/pull/602))

## v0.40.0 [2023-03-31]

_What's new?_

- New tables added
  - [azure_app_service_web_app_slot](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_app_service_web_app_slot) ([#592](https://github.com/turbot/steampipe-plugin-azure/pull/592))
  - [azure_cosmosdb_restorable_database_account](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cosmosdb_restorable_database_account) ([#596](https://github.com/turbot/steampipe-plugin-azure/pull/596))
  - [azure_firewall_policy](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_firewall_policy) ([#598](https://github.com/turbot/steampipe-plugin-azure/pull/598))

_Enhancements_

- Added column `restore_parameters` to `azure_cosmosdb_account` table. ([#594](https://github.com/turbot/steampipe-plugin-azure/pull/594))

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.3.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v530-2023-03-16) which includes fixes for query cache pending item mechanism and aggregator connections not working for dynamic tables. ([#599](https://github.com/turbot/steampipe-plugin-azure/pull/599))

## v0.39.0 [2023-03-24]

_What's new?_

- New tables added
  - [azure_cosmosdb_mongo_collection](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cosmosdb_mongo_collection) ([#589](https://github.com/turbot/steampipe-plugin-azure/pull/589))
  - [azure_private_dns_zone](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_private_dns_zone) ([#583](https://github.com/turbot/steampipe-plugin-azure/pull/583)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Enhancements_

- Added column `throughput_settings` to `azure_cosmosdb_mongo_database` table. ([#587](https://github.com/turbot/steampipe-plugin-azure/pull/587))
- Added column `backup_policy` to `azure_cosmosdb_account` table. ([#585](https://github.com/turbot/steampipe-plugin-azure/pull/585))

## v0.38.0 [2023-03-15]

_What's new?_

- New tables added
  - [azure_application_insight](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_application_insight) ([#579](https://github.com/turbot/steampipe-plugin-azure/pull/579))
  - [azure_bastion_host](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_bastion_host) ([#580](https://github.com/turbot/steampipe-plugin-azure/pull/580))
  - [azure_compute_ssh_key](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_ssh_key) ([#560](https://github.com/turbot/steampipe-plugin-azure/pull/560)) (Thanks [@srgg](https://github.com/srgg) for the contribution!)
  - [azure_dns_zone](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_dns_zone) ([#575](https://github.com/turbot/steampipe-plugin-azure/pull/575)) (Thanks [@pdecat](https://github.com/pdecat) for the contribution!)

_Bug fixes_

- Fixed column name typo in `azure_compute_virtual_machine_scale_set_network_interface` table. ([#573](https://github.com/turbot/steampipe-plugin-azure/pull/573)) (Thanks [@jackdelab](https://github.com/jackdelab) for the contribution!)

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v5.2.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v520-2023-03-02) which includes fixes for query cache pending item mechanism and aggregator connections not working for dynamic tables. ([#574](https://github.com/turbot/steampipe-plugin-azure/pull/574))

## v0.37.0 [2023-02-22]

_What's new?_

- New tables added
  - [azure_automation_account](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_automation_account) ([#569](https://github.com/turbot/steampipe-plugin-azure/pull/569))
  - [azure_automation_variable](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_automation_variable) ([#571](https://github.com/turbot/steampipe-plugin-azure/pull/571))

## v0.36.0 [2023-02-10]

_Enhancements_

- Added column `vnet_rules` to `azure_mysql_server` table. ([#558](https://github.com/turbot/steampipe-plugin-azure/pull/558))

_Bug fixes_

- Fixed the `ip_configurations` column in `azure_firewall` table to return `null` instead of a panic error when no IP configuration is set on the Azure firewall. ([#561](https://github.com/turbot/steampipe-plugin-azure/pull/561)) (Thanks [@mdaguete](https://github.com/mdaguete) for the contribution!!)

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v4.1.12](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v4112-2023-02-09) which fixes the query caching functionality. ([#565](https://github.com/turbot/steampipe-plugin-azure/pull/565))

## v0.35.1 [2023-01-10]

_Bug fixes_

- Fixed the `vulnerability_assessment_scan_records` column of the `azure_sql_database` table to return `nil` instead of an error when vulnerability assessment settings are unavailable for a SQL database. ([#552](https://github.com/turbot/steampipe-plugin-azure/pull/552))
- Fixed the `ip_configurations` column of the `azure_subnet` table to return `nil` instead of an error when IP configuration details are unavailable for a subnet. ([#556](https://github.com/turbot/steampipe-plugin-azure/pull/556))

## v0.35.0 [2022-11-25]

_What's new?_

- New tables added
  - [azure_compute_virtual_machine_scale_set_network_interface](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_scale_set_network_interface) ([#537](https://github.com/turbot/steampipe-plugin-azure/pull/537))
  - [azure_key_vault_key_version](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_key_version) ([#549](https://github.com/turbot/steampipe-plugin-azure/pull/549))

## v0.34.2 [2022-11-11]

_Bug fixes_

- Fixed the authentication flow to correctly refresh expired Azure CLI token credentials. ([#544](https://github.com/turbot/steampipe-plugin-azure/pull/544))

## v0.34.1 [2022-11-10]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v4.1.8](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v418-2022-09-08) which increases the default open file limit. ([#543](https://github.com/turbot/steampipe-plugin-azure/pull/543))

## v0.34.0 [2022-11-07]

_What's new?_

- New tables added
  - [azure_nat_gateway](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_nat_gateway) ([#533](https://github.com/turbot/steampipe-plugin-azure/pull/533))

_Enhancements_

- Updated the `docs/index.md` file to include multi-subscription configuration examples. ([#538](https://github.com/turbot/steampipe-plugin-azure/pull/538))
- Added column `apps` to the `azure_app_service_plan` table. ([#536](https://github.com/turbot/steampipe-plugin-azure/pull/536))

_Bug fixes_

- Fixed the column `virtual_network_rules` of the `azure_cosmosdb_account` table to correctly return data instead of `null`. ([#532](https://github.com/turbot/steampipe-plugin-azure/pull/532))
- Fixed the `azure_app_configuration table` table to correctly return results instead of returning an error. ([#531](https://github.com/turbot/steampipe-plugin-azure/pull/531))
- Fixed `capabilities`, `costs`, `location_info` and `restrictions` columns in `azure_compute_resource_sku` table to correctly return data instead of an empty array. ([#528](https://github.com/turbot/steampipe-plugin-azure/pull/528))
- Fixed invalid references to `GCP Monitor` in various `azure_compute_*` table documents. ([#520](https://github.com/turbot/steampipe-plugin-azure/pull/520)) (Thanks [@JoshRosen](https://github.com/JoshRosen) for the fix!)

## v0.33.0 [2022-09-29]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v4.1.7](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v417-2022-09-08) which includes several caching and memory management improvements. ([#514](https://github.com/turbot/steampipe-plugin-azure/pull/514))
- Recompiled plugin with Go version `1.19`. ([#514](https://github.com/turbot/steampipe-plugin-azure/pull/514))

## v0.32.0 [2022-09-15]

_Enhancements_

- Added column `diagnostic_logs_configuration` to `azure_app_service_web_app` table. ([#517](https://github.com/turbot/steampipe-plugin-azure/pull/517))

_Bug fixes_

- Fixed `location` -> `region` column names in `azure_virtual_network` table doc examples. ([#511](https://github.com/turbot/steampipe-plugin-azure/pull/511))

_Deprecated_

- Updated `azure_ad_group`, `azure_ad_service_principal`, and `azure_ad_user` tables (deprecated in v0.20.0) to no longer return results and instead return an error and suggest the respective replacement table. These tables will be removed entirely from this plugin in a future version.

## v0.31.0 [2022-07-22]

_Dependencies_

- Recompiled plugin with [steampipe-plugin-sdk v3.3.2](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v332--2022-07-11) which includes several caching fixes. ([#508](https://github.com/turbot/steampipe-plugin-azure/pull/508))

## v0.30.0 [2022-07-01]

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v3.3.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v331--2022-06-30). ([#500](https://github.com/turbot/steampipe-plugin-azure/pull/500))

## v0.29.0 [2022-06-27]

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v3.3.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v330--2022-6-22). ([#498](https://github.com/turbot/steampipe-plugin-azure/pull/498))

## v0.28.0 [2022-06-09]

_What's new?_

- Added `ignore_error_codes` config arg to provide users the ability to set a list of additional Azure error codes to ignore while running queries. For instance, to ignore some common access denied errors, which is helpful when running with limited permissions, set the argument `ignore_error_codes = ["UnauthorizedOperation", "InsufficientAccountPermissions"]`. For more information, please see [Azure plugin configuration](https://hub.steampipe.io/plugins/turbot/azure#configuration). ([#495](https://github.com/turbot/steampipe-plugin-azure/pull/495))

_Bug fixes_

- Fixed `azure_mssql_elasticpool`, `azure_mysql_flexible_server`, `azure_policy_assignment`, `azure_public_ip` and `azure_storage_share_file` tables to correctly return data instead of an empty row. ([#495](https://github.com/turbot/steampipe-plugin-azure/pull/495))

## v0.27.2 [2022-06-01]

_Bug fixes_

- Fixed the `access_control` column in `azure_logic_app_workflow` table to consistently return `null` instead of intermittently returning `{}` when no data is available. ([#486](https://github.com/turbot/steampipe-plugin-azure/pull/486))

## v0.27.1 [2022-05-23]

_Bug fixes_

- Fixed the Slack community links in README and docs/index.md files. ([#489](https://github.com/turbot/steampipe-plugin-azure/pull/489))

## v0.27.0 [2022-05-05]

_What's new?_

- New tables added
  - [azure_security_center_automation](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_automation) ([#481](https://github.com/turbot/steampipe-plugin-azure/pull/481))
  - [azure_security_center_sub_assessment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_sub_assessment) ([#482](https://github.com/turbot/steampipe-plugin-azure/pull/482))

_Enhancements_

- Added `ip_configurations` column to `azure_subnet` table. ([#483](https://github.com/turbot/steampipe-plugin-azure/pull/483))

## v0.26.0 [2022-04-27]

_What's new?_

- New tables added
  - [azure_mysql_flexible_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mysql_flexible_server) ([#476](https://github.com/turbot/steampipe-plugin-azure/pull/476))

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v3.1.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v310--2022-03-30) and Go version `1.18`. ([#471](https://github.com/turbot/steampipe-plugin-azure/pull/471))
- Added support for native Linux ARM and Mac M1 builds. ([#479](https://github.com/turbot/steampipe-plugin-azure/pull/479))

_Bug fixes_

- `azure_storage_share_file` table has been updated to handle `FeatureNotSupportedForAccount` error when the storage type is `BlockBlobStorage` ([#478](https://github.com/turbot/steampipe-plugin-azure/pull/478))

## v0.25.0 [2022-04-05]

_What's new?_

- New tables added
  - [azure_management_group](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_management_group) ([#460](https://github.com/turbot/steampipe-plugin-azure/pull/460))
  - [azure_storage_share_file](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_storage_share_file) ([#464](https://github.com/turbot/steampipe-plugin-azure/pull/464))

_Enhancements_

- Fixed the `network_access_policy` column of `azure_compute_disk` table to correctly return the network access policy instead of null ([#447](https://github.com/turbot/steampipe-plugin-azure/pull/447))
- Updated the data type of `create_mode` and `read_scale` columns to `string` in `azure_sql_database` table ([#459](https://github.com/turbot/steampipe-plugin-azure/pull/459))

_Bug fixes_

- `azure_storage_table` and `azure_storage_queue` tables have been updated to handle the `FeatureNotSupportedForAccount` error when the storage type is `BlockBlobStorage` ([#467](https://github.com/turbot/steampipe-plugin-azure/pull/467)) ([#465](https://github.com/turbot/steampipe-plugin-azure/pull/465))

## v0.24.0 [2022-03-23]

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v2.1.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v211--2022-03-10) ([#449](https://github.com/turbot/steampipe-plugin-azure/pull/449))

## v0.23.2 [2022-01-19]

_Bug fixes_

- Fixed: Authentication session credentials are now cached correctly ([#442](https://github.com/turbot/steampipe-plugin-azure/pull/442))

## v0.23.1 [2022-01-07]

_Bug fixes_

- Renamed column `environment_name` to `cloud_environment` across all the tables to remain consistent with Azure documentation ([#438](https://github.com/turbot/steampipe-plugin-azure/pull/438))

## v0.23.0 [2022-01-05]

_What's new?_

- New tables added
  - [azure_compute_virtual_machine_scale_set_vm](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_scale_set_vm) ([#425](https://github.com/turbot/steampipe-plugin-azure/pull/425))

_Enhancements_

- Added column `environment_name` across all the tables ([#424](https://github.com/turbot/steampipe-plugin-azure/pull/424))
- Added column `diagnostic_settings` to `azure_storage_account` table ([#432](https://github.com/turbot/steampipe-plugin-azure/pull/432))
- Added column `server_configurations` to `azure_mysql_server` table ([#429](https://github.com/turbot/steampipe-plugin-azure/pull/429))
- `azure_storage_account`, `azure_storage_blob_service`, `azure_storage_container`, `azure_storage_queue`, `azure_storage_table` and `azure_storage_table_service` tables have been updated to handle the `FeatureNotSupportedForAccount` error when the storage type is `FileStorage` ([#418](https://github.com/turbot/steampipe-plugin-azure/pull/418))
- Recompiled plugin with [steampipe-plugin-sdk v1.8.3](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v183--2021-12-23) ([#431](https://github.com/turbot/steampipe-plugin-azure/pull/431))

_Bug fixes_

- `immutability_policy` column in `azure_storage_container` table will now correctly return the data instead of returning null when immutability policy is set to a storage container ([#434](https://github.com/turbot/steampipe-plugin-azure/pull/434))

## v0.22.0 [2021-12-15]

_Enhancements_

- Added `os_name` and `os_version` columns to the `azure_compute_virtual_machine` table ([#420](https://github.com/turbot/steampipe-plugin-azure/pull/420))

## v0.21.1 [2021-12-02]

_Enhancements_

- Updated the descriptions for `azure_ad_group`, `azure_ad_service_principal` and `azure_ad_user` tables to reflect the deprecation status ([#414](https://github.com/turbot/steampipe-plugin-azure/pull/414))

_Bug fixes_

- Fixed `azure_ad_group`, `azure_ad_service_principal` and `azure_ad_user` tables to use `GraphEndpoint` instead of `ResourceManagerEndpoint` to make the API calls ([#413](https://github.com/turbot/steampipe-plugin-azure/pull/413))

## v0.21.0 [2021-11-23]

_Enhancements_

- Recompiled plugin Go version 1.17 ([#408](https://github.com/turbot/steampipe-plugin-azure/pull/408))
- Recompiled plugin with [steampipe-plugin-sdk v1.8.2](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v182--2021-11-22) ([#406](https://github.com/turbot/steampipe-plugin-azure/pull/406))

## v0.20.0 [2021-10-26]

_Enhancements_

- Updated: Add context cancellation handling to all the tables ([#343](https://github.com/turbot/steampipe-plugin-azure/pull/343))
- Recompiled plugin with [steampipe-plugin-sdk v1.7.0](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v170--2021-10-18) ([#400](https://github.com/turbot/steampipe-plugin-azure/pull/400))
- The configuration section in the docs/index.md file now includes additional information on different methods of setting up credentials in the `azure.spc` file ([268](https://github.com/turbot/steampipe-plugin-azure/pull/268))


_Bug fixes_

- Fixed: Authentication now works properly for non-public cloud environments ([268](https://github.com/turbot/steampipe-plugin-azure/pull/268))

_Deprecated_

- The following tables have been deprecated since they are now maintained in the [azuread plugin](https://hub.steampipe.io/plugins/turbot/azuread/tables). These tables will be removed in the next major version. We recommend updating any scripts or workflows that use these tables to use the equivalent tables in the Azure AD plugin instead.
  - [azure_ad_group](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_ad_group) (replaced by [azuread_group](https://hub.steampipe.io/plugins/turbot/azuread/tables/azuread_group))
  - [azure_ad_service_principal](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_ad_service_principal) (replaced by [azuread_service_principal](https://hub.steampipe.io/plugins/turbot/azuread/tables/azuread_service_principal))
  - [azure_ad_user](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_ad_user) (replaced by [azuread_user](https://hub.steampipe.io/plugins/turbot/azuread/tables/azuread_user))

## v0.19.0 [2021-10-07]

_What's new?_

- New tables added
  - [azure_app_configuration](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_app_configuration) ([#344](https://github.com/turbot/steampipe-plugin-azure/pull/344))
  - [azure_application_gateway](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_application_gateway) ([#316](https://github.com/turbot/steampipe-plugin-azure/pull/316))
  - [azure_cognitive_account](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_cognitive_account) ([#301](https://github.com/turbot/steampipe-plugin-azure/pull/301))
  - [azure_compute_disk_access](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_access) ([#288](https://github.com/turbot/steampipe-plugin-azure/pull/288))
  - [azure_databox_edge_device](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_databox_edge_device) ([#377](https://github.com/turbot/steampipe-plugin-azure/pull/377))
  - [azure_eventgrid_domain](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_eventgrid_domain) ([#314](https://github.com/turbot/steampipe-plugin-azure/pull/314))
  - [azure_eventgrid_topic](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_eventgrid_topic) ([#352](https://github.com/turbot/steampipe-plugin-azure/pull/352))
  - [azure_frontdoor](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_frontdoor) ([#362](https://github.com/turbot/steampipe-plugin-azure/pull/362))
  - [azure_hdinsight_cluster](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_hdinsight_cluster) ([#395](https://github.com/turbot/steampipe-plugin-azure/pull/395))
  - [azure_healthcare_service](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_healthcare_service) ([#345](https://github.com/turbot/steampipe-plugin-azure/pull/345))
  - [azure_hpc_cache](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_hpc_cache) ([#374](https://github.com/turbot/steampipe-plugin-azure/pull/374))
  - [azure_hybrid_compute_machine](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_hybrid_compute_machine) ([#378](https://github.com/turbot/steampipe-plugin-azure/pull/378))
  - [azure_hybrid_kubernetes_connected_cluster](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_hybrid_kubernetes_connected_cluster) ([#376](https://github.com/turbot/steampipe-plugin-azure/pull/376))
  - [azure_iothub_dps](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_iothub_dps) ([#363](https://github.com/turbot/steampipe-plugin-azure/pull/363))
  - [azure_kusto_cluster](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_kusto_cluster) ([#369](https://github.com/turbot/steampipe-plugin-azure/pull/369))
  - [azure_machine_learning_workspace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_machine_learning_workspace) ([#315](https://github.com/turbot/steampipe-plugin-azure/pull/315))
  - [azure_mssql_virtual_machine](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mssql_virtual_machine) ([#313](https://github.com/turbot/steampipe-plugin-azure/pull/313))
  - [azure_service_fabric_cluster](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_service_fabric_cluster) ([#310](https://github.com/turbot/steampipe-plugin-azure/pull/310))
  - [azure_signalr_service](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_signalr_service) ([#328](https://github.com/turbot/steampipe-plugin-azure/pull/328))
  - [azure_spring_cloud_service](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_spring_cloud_service) ([#347](https://github.com/turbot/steampipe-plugin-azure/pull/347))
  - [azure_storage_sync](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_storage_sync) ([#326](https://github.com/turbot/steampipe-plugin-azure/pull/326))
  - [azure_synapse_workspace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_synapse_workspace) ([#346](https://github.com/turbot/steampipe-plugin-azure/pull/346))

_Enhancements_

- Added `encryption_scope` column to `azure_storage_account` table ([#392](https://github.com/turbot/steampipe-plugin-azure/pull/392))
- Added `security_profile` column to `azure_compute_virtual_machine` table ([#387](https://github.com/turbot/steampipe-plugin-azure/pull/387))
- Added `public_network_access` and `minimal_tls_version` column to `azure_sql_server` table ([#371](https://github.com/turbot/steampipe-plugin-azure/pull/371))
- Added `guest_configuration_assignments` column to `azure_compute_virtual_machine` table ([#353](https://github.com/turbot/steampipe-plugin-azure/pull/353)) ([#380](https://github.com/turbot/steampipe-plugin-azure/pull/380))
- Added `cluster_settings` column to `azure_app_service_environment` table ([#360](https://github.com/turbot/steampipe-plugin-azure/pull/360))
- Added `developer_portal_url`, `disable_gateway`, `enable_client_certificate`, `api_version_constraint`, `certificates`, `custom_properties`, `identity_user_assigned_identities`, `virtual_network_type`, `restore`, `scm_url`, `zones` and `diagnostic_settings` columns to `azure_api_management` table ([#336](https://github.com/turbot/steampipe-plugin-azure/pull/336))
- Added `security_alert_policies` column to `azure_mssql_managed_instance` table ([#333](https://github.com/turbot/steampipe-plugin-azure/pull/333))
- Added `private_endpoint_connections` column to `azure_eventhub_namespace` table ([#331](https://github.com/turbot/steampipe-plugin-azure/pull/331))
- Added `private_endpoint_connections` column to `azure_servicebus_namespace` table ([#334](https://github.com/turbot/steampipe-plugin-azure/pull/334))
- Added `server_keys` column to `azure_mysql_server` table ([#337](https://github.com/turbot/steampipe-plugin-azure/pull/337))
- Added `identity` column to `azure_compute_virtual_machine` table ([#341](https://github.com/turbot/steampipe-plugin-azure/pull/341))
- Added `server_keys` column to `azure_postgresql_server` table ([#299](https://github.com/turbot/steampipe-plugin-azure/pull/299))
- Added `private_endpoint_connections` column to `azure_key_vault` table ([#306](https://github.com/turbot/steampipe-plugin-azure/pull/306)) ([#342](https://github.com/turbot/steampipe-plugin-azure/pull/342))
- Added `private_endpoint_connections` column to `azure_sql_server` table ([#300](https://github.com/turbot/steampipe-plugin-azure/pull/300))
- Added `private_endpoint_connections` column to `azure_data_factory` table ([#298](https://github.com/turbot/steampipe-plugin-azure/pull/298))

_Bug fixes_

- Querying column `encryption` in table `azure_servicebus_namespace` now render all available properties ([#366](https://github.com/turbot/steampipe-plugin-azure/pull/366))
- Querying column `cluster_arm_id` in table `azure_eventhub_namespace` no longer return `nil` if available ([#351](https://github.com/turbot/steampipe-plugin-azure/pull/351))
- Querying column `private_endpoint_connections` in table `azure_mysql_server` now render all available properties ([#338](https://github.com/turbot/steampipe-plugin-azure/pull/338))
- Querying column `private_endpoint_connections` in table `azure_postgresql_server` now render all available properties ([#339](https://github.com/turbot/steampipe-plugin-azure/pull/339))
- Querying column `encryption_protector` in table `azure_sql_server` now render all available properties ([#361](https://github.com/turbot/steampipe-plugin-azure/pull/361))


## v0.18.0 [2021-08-25]

_What's new?_

- New tables added
  - [azure_key_vault_deleted_vault](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_deleted_vault) ([#263](https://github.com/turbot/steampipe-plugin-azure/pull/263))
  - [azure_lb_backend_address_pool](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb_backend_address_pool) ([#266](https://github.com/turbot/steampipe-plugin-azure/pull/266))
  - [azure_lb_nat_rule](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb_nat_rule) ([#267](https://github.com/turbot/steampipe-plugin-azure/pull/267))
  - [azure_lb_outbound_rule](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb_outbound_rule) ([#264](https://github.com/turbot/steampipe-plugin-azure/pull/264))
  - [azure_mssql_elasticpool](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mssql_elasticpool) ([#276](https://github.com/turbot/steampipe-plugin-azure/pull/276))
  - [azure_mssql_managed_instance](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mssql_managed_instance) ([#277](https://github.com/turbot/steampipe-plugin-azure/pull/277))

_Enhancements_

- Updated: Add `vulnerability_assessments` and `vulnerability_assessment_scan_records` columns in `azure_sql_database` table ([#279](https://github.com/turbot/steampipe-plugin-azure/pull/279))


## v0.17.0 [2021-08-13]

_What's new?_

- New tables added
  - [azure_compute_virtual_machine_scale_set](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_scale_set) ([#249](https://github.com/turbot/steampipe-plugin-azure/pull/249))
  - [azure_data_lake_analytics_account](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_lake_analytics_account) ([#253](https://github.com/turbot/steampipe-plugin-azure/pull/253))
  - [azure_lb](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb) ([#231](https://github.com/turbot/steampipe-plugin-azure/pull/231))
  - [azure_lb_probe](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb_probe) ([#238](https://github.com/turbot/steampipe-plugin-azure/pull/238))
  - [azure_lb_rule](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_lb_rule) ([#235](https://github.com/turbot/steampipe-plugin-azure/pull/235))
  - [azure_resource_link](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_resource_link) ([#252](https://github.com/turbot/steampipe-plugin-azure/pull/252))
  - [azure_search_service](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_search_service) ([#257](https://github.com/turbot/steampipe-plugin-azure/pull/257))

_Enhancements_

- Updated: Add `retention_policy_id`, `retention_policy_name`, `retention_policy_type` and `retention_policy_property` columns in `azure_sql_database` table ([#255](https://github.com/turbot/steampipe-plugin-azure/pull/255))

_Bug fixes_

- Fixed: Integration test issues for several tables ([#259](https://github.com/turbot/steampipe-plugin-azure/pull/259))
- Fixed: Expired CLI authentication tokens will now automatically be refreshed ([#234](https://github.com/turbot/steampipe-plugin-azure/pull/234))

## v0.16.0 [2021-08-11]

_What's new?_

- New tables added
  - [azure_batch_account](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_batch_account) ([#242](https://github.com/turbot/steampipe-plugin-azure/pull/242))
  - [azure_data_lake_store](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_lake_store) ([#217](https://github.com/turbot/steampipe-plugin-azure/pull/217))
  - [azure_iothub](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_iothub) ([#232](https://github.com/turbot/steampipe-plugin-azure/pull/232))
  - [azure_key_vault_managed_hardware_security_module](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_managed_hardware_security_module) ([#236](https://github.com/turbot/steampipe-plugin-azure/pull/236))
  - [azure_logic_app_workflow](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_logic_app_workflow) ([#230](https://github.com/turbot/steampipe-plugin-azure/pull/230))
  - [azure_recovery_services_vault](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_recovery_services_vault) ([#243](https://github.com/turbot/steampipe-plugin-azure/pull/243))
  - [azure_stream_analytics_job](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_stream_analytics_job) ([#246](https://github.com/turbot/steampipe-plugin-azure/pull/246))

_Enhancements_

- Updated: Add `diagnostic_settings` column in `azure_network_security_group` table ([#247](https://github.com/turbot/steampipe-plugin-azure/pull/247))
- Updated: Add `ExtensionType` property in `extensions` column for `azure_compute_virtual_machine` table ([#229](https://github.com/turbot/steampipe-plugin-azure/pull/229))
- Updated: Add `enable_automatic_updates`, `provision_vm_agent_windows`, `time_zone`, `additional_unattend_content`, `patch_settings` and `win_rm` columns in `azure_compute_virtual_machine` table ([#223](https://github.com/turbot/steampipe-plugin-azure/pull/223))
- Updated: Add `diagnostic_settings` column in `azure_servicebus_namespace` table ([#225](https://github.com/turbot/steampipe-plugin-azure/pull/225))
- Updated: Add `diagnostic_settings` column in `azure_eventhub_namespace` table ([#226](https://github.com/turbot/steampipe-plugin-azure/pull/226))
- Updated: Add `network_acls` column in `azure_key_vault` table ([#220](https://github.com/turbot/steampipe-plugin-azure/pull/220))
- Updated: Add `virtual_network_rules` column in `azure_sql_server` table ([#227](https://github.com/turbot/steampipe-plugin-azure/pull/227))
- Updated: Recompiled plugin with [steampipe-plugin-sdk v1.4.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v141--2021-07-20) ([#207](https://github.com/turbot/steampipe-plugin-azure/pull/207))

_Bug fixes_

- Fixed: Pagination for listing resources for all tables ([#254](https://github.com/turbot/steampipe-plugin-azure/pull/254))<br/>
  _This bug impacted all the tables in plugin. Now tables will not go into infinite loop for large number of resources._
- Fixed: Improve properties of `firewall_rules` column in `azure_sql_server` table ([#237](https://github.com/turbot/steampipe-plugin-azure/pull/237))

## v0.15.0 [2021-07-31]

_What's new?_

- New tables added
  - [azure_container_registry](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_container_registry) ([#196](https://github.com/turbot/steampipe-plugin-azure/pull/196))
  - [azure_eventhub_namespace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_eventhub_namespace) ([#201](https://github.com/turbot/steampipe-plugin-azure/pull/201))
  - [azure_mariadb_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mariadb_server) ([#206](https://github.com/turbot/steampipe-plugin-azure/pull/206))
  - [azure_redis_cache](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_redis_cache) ([#203](https://github.com/turbot/steampipe-plugin-azure/pull/203))
  - [azure_security_center_jit_network_access_policy](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_jit_network_access_policy) ([#192](https://github.com/turbot/steampipe-plugin-azure/pull/192))
  - [azure_servicebus_namespace](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_servicebus_namespace) ([#200](https://github.com/turbot/steampipe-plugin-azure/pull/200))

_Enhancements_

- Updated: Add column `vnet_connection` to `azure_app_service_web_app` table ([#204](https://github.com/turbot/steampipe-plugin-azure/pull/204))

## v0.14.0 [2021-07-22]

_What's new?_

- New tables added
  - [azure_data_factory_pipeline](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_factory_pipeline) ([#169](https://github.com/turbot/steampipe-plugin-azure/pull/169))

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v1.3.1](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v131--2021-07-15)

_Bug fixes_

- Fixed: `azure_virtual_network_gateway` table's parent hydrate now lists resource groups instead of virtual networks to prevent duplicate rows ([#181](https://github.com/turbot/steampipe-plugin-azure/pull/181))

## v0.13.0 [2021-07-13]

_What's new?_

- New tables added
  - [azure_compute_disk_metric_read_ops](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_read_ops) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_disk_metric_read_ops_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_read_ops_daily) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_disk_metric_read_ops_hourly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_read_ops_hourly) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_disk_metric_write_ops](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_write_ops) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_disk_metric_write_ops_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_write_ops_daily) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_disk_metric_write_ops_hourly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_disk_metric_write_ops_hourly) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_virtual_machine_metric_cpu_utilization](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_cpu_utilization) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_virtual_machine_metric_cpu_utilization_daily](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_cpu_utilization_daily) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_compute_virtual_machine_metric_cpu_utilization_hourly](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_compute_virtual_machine_metric_cpu_utilization_hourly) ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
  - [azure_data_factory](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_factory) ([#158](https://github.com/turbot/steampipe-plugin-azure/pull/158))
  - [azure_data_factory_dataset](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_data_factory_dataset) ([#168](https://github.com/turbot/steampipe-plugin-azure/pull/168))
  - [azure_express_route_circuit](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_express_route_circuit) ([#170](https://github.com/turbot/steampipe-plugin-azure/pull/170))
  - [azure_virtual_network_gateway](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_virtual_network_gateway) ([#157](https://github.com/turbot/steampipe-plugin-azure/pull/157))

_Enhancements_

- Updated: `azure-sdk-for-go` to `v55.4.0+incompatible` ([#166](https://github.com/turbot/steampipe-plugin-azure/pull/166))
- Updated: Change several metric table function names to be consistent with naming standards ([#173](https://github.com/turbot/steampipe-plugin-azure/pull/173))

_Bug fixes_

- Fixed: Integration tests for several tables and remove unused integration tests ([#175](https://github.com/turbot/steampipe-plugin-azure/pull/175))

## v0.12.0 [2021-07-01]

_Enhancements_

- Updated: Add `lifecycle_management_policy` column to `azure_storage_account` table ([#155](https://github.com/turbot/steampipe-plugin-azure/pull/155))

## v0.11.0 [2021-06-03]

_What's new?_

- New tables added
  - [azure_policy_definition](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_policy_definition) ([#141](https://github.com/turbot/steampipe-plugin-azure/pull/141))
  - [azure_tenant](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_tenant) ([#142](https://github.com/turbot/steampipe-plugin-azure/pull/142))

## v0.10.0 [2021-05-27]

_What's new?_

- Updated plugin license to Apache 2.0 per [turbot/steampipe#488](https://github.com/turbot/steampipe/issues/488)
- New tables added
  - [azure_storage_blob](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_storage_blob) ([#133](https://github.com/turbot/steampipe-plugin-azure/pull/133))

_Bug fixes_

- Fixed: Improved error messages when we fail to get credentials from the Azure CLI ([#137](https://github.com/turbot/steampipe-plugin-azure/pull/137))

## v0.9.0 [2021-05-20]

_What's new?_

- New tables added
  - [azure_policy_assignment](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_policy_assignment) ([#123](https://github.com/turbot/steampipe-plugin-azure/pull/123))
  - [azure_security_center_setting](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_setting) ([#115](https://github.com/turbot/steampipe-plugin-azure/pull/115))
  - [azure_security_center_subscription_pricing](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_subscription_pricing) ([#135](https://github.com/turbot/steampipe-plugin-azure/pull/135))
  - [azure_subscription](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_subscription) ([#132](https://github.com/turbot/steampipe-plugin-azure/pull/132))

## v0.8.0 [2021-05-13]

_What's new?_

- New tables added
  - [azure_security_center_auto_provisioning](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_auto_provisioning) ([#117](https://github.com/turbot/steampipe-plugin-azure/pull/117))
  - [azure_security_center_contact](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_security_center_contact) ([#121](https://github.com/turbot/steampipe-plugin-azure/pull/121))

_Enhancements_

- Updated: README.md and docs/index.md now contain links to our Slack community ([#129](https://github.com/turbot/steampipe-plugin-azure/pull/129))
- Updated: Bump lodash from 4.17.20 to 4.17.21 in /azure-test ([#126](https://github.com/turbot/steampipe-plugin-azure/pull/126))

## v0.7.0 [2021-05-06]

_What's new?_

- New tables added
  - [azure_kubernetes_cluster](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_kubernetes_cluster) ([#83](https://github.com/turbot/steampipe-plugin-azure/pull/83))

_Enhancements_

- Updated: Add `identity` column to `azure_app_service_web_app` table ([#90](https://github.com/turbot/steampipe-plugin-azure/pull/90))
- Updated: Add `os_disk_vhd_uri` column to `azure_compute_virtual_machine` table ([#88](https://github.com/turbot/steampipe-plugin-azure/pull/88))

_Bug fixes_

- Fixed: The get calls in the `azure_key_vault_secret` table should not fail for disabled secrets ([#111](https://github.com/turbot/steampipe-plugin-azure/pull/111))

## v0.6.0 [2021-04-29]

_What's new?_

- New tables added
  - [azure_key_vault_key](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_key) ([#73](https://github.com/turbot/steampipe-plugin-azure/pull/73))
  - [azure_network_watcher_flow_log](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_network_watcher_flow_log) ([#61](https://github.com/turbot/steampipe-plugin-azure/pull/61))

_Enhancements_

- Updated: Add `extensions` column to `azure_compute_virtual_machine` table ([#85](https://github.com/turbot/steampipe-plugin-azure/pull/85))

_Bug fixes_

- Fixed: `azure_key_vault` table queries no longer crash when getting vault diagnostic settings ([#107](https://github.com/turbot/steampipe-plugin-azure/pull/107))
- Fixed: `deleted_time` and `last_modified_time` columns now show the correct dates in `azure_storage_container` table ([#106](https://github.com/turbot/steampipe-plugin-azure/pull/106))
- Fixed: `encryption_key_vault_properties_last_rotation_time` column now shows the correct date in `azure_storage_account` table ([#101](https://github.com/turbot/steampipe-plugin-azure/pull/101))
- Fixed: `subscription_id` column now displays the correct subscription ID in `azure_diagnostic_setting` table ([#99](https://github.com/turbot/steampipe-plugin-azure/pull/99))
- Fixed: Column name in example query in `azure_key_vault_secret` table doc ([#108](https://github.com/turbot/steampipe-plugin-azure/pull/108))

## v0.5.0 [2021-04-22]

_What's new?_

- New tables added
  - [azure_diagnostic_setting](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_diagnostic_setting) ([#70](https://github.com/turbot/steampipe-plugin-azure/pull/70))
  - [azure_key_vault_secret](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_key_vault_secret) ([#76](https://github.com/turbot/steampipe-plugin-azure/pull/76))
  - [azure_log_alert](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_log_alert) ([#70](https://github.com/turbot/steampipe-plugin-azure/pull/70))
  - [azure_log_profile](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_log_profile) ([#70](https://github.com/turbot/steampipe-plugin-azure/pull/70))
  - [azure_sql_database](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_sql_database) ([#93](https://github.com/turbot/steampipe-plugin-azure/pull/93))

_Enhancements_

- Updated: Add `diagnostic_settings` column to `azure_key_vault` table ([#96](https://github.com/turbot/steampipe-plugin-azure/pull/96))
- Updated: Add `queue` prefix to various queue logging columns in `azure_storage_account` table ([#94](https://github.com/turbot/steampipe-plugin-azure/pull/94))

_Bug fixes_

- Fixed: List calls should not infinitely loop in `azure_key_vault` table ([#82](https://github.com/turbot/steampipe-plugin-azure/pull/82))

## v0.4.0 [2021-04-08]

_What's new?_

- New tables added
  - [azure_mysql_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_mysql_server) ([#66](https://github.com/turbot/steampipe-plugin-azure/pull/66))
  - [azure_postgresql_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_postgresql_server) ([#64](https://github.com/turbot/steampipe-plugin-azure/pull/64))
  - [azure_storage_container](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_storage_container) ([#71](https://github.com/turbot/steampipe-plugin-azure/pull/71))

_Enhancements_

- Updated: Add `auth_settings` and `configuration` columns to `azure_app_service_function_app` table ([#77](https://github.com/turbot/steampipe-plugin-azure/pull/77))
- Updated: Add `auth_settings` and `configuration` columns to `azure_app_service_web_app` table ([#77](https://github.com/turbot/steampipe-plugin-azure/pull/77))
- Updated: Add `blob_service_logging` column to `azure_storage_account` table ([#80](https://github.com/turbot/steampipe-plugin-azure/pull/80))

_Bug fixes_

- Fixed: The table `azure_sql_server` should return `null` instead of an empty object for columns with missing data ([#68](https://github.com/turbot/steampipe-plugin-azure/pull/68))

## v0.3.1 [2021-03-25]

_Enhancements_

- Recompiled plugin with [steampipe-plugin-sdk v0.2.6](https://github.com/turbot/steampipe-plugin-sdk/blob/main/CHANGELOG.md#v026-2021-03-18)

_Documentation_

- Fixed various example queries in `azure_app_service_web_app` table document ([#59](https://github.com/turbot/steampipe-plugin-azure/pull/59))

## v0.3.0 [2021-03-11]

_What's new?_

- New tables added
  - [azure_sql_server](https://hub.steampipe.io/plugins/turbot/azure/tables/azure_sql_server)

_Bug fixes_

- Removed use of deprecated `ItemFromKey` function from all tables

## v0.2.2 [2021-03-02]

_Bug fixes_

- Recompiled plugin with latest [steampipe-plugin-sdk](https://github.com/turbot/steampipe-plugin-sdk) to resolve issue:
  - Fix tables failing with error similar to `Error: pq: rpc error: code = Internal desc = get hydrate function getAdGroup failed with panic interface conversion: interface {} is nil, not *graphrbac.ADGroup`([#29](https://github.com/turbot/steampipe-plugin-azure/issues/29)).

## v0.2.1 [2021-02-25]

_Bug fixes_

- Recompiled plugin with latest [steampipe-plugin-sdk](https://github.com/turbot/steampipe-plugin-sdk) to resolve SDK issues:
  - Fix error for missing required quals [#40](https://github.com/turbot/steampipe-plugin-sdk/issues/42).
  - Queries fail with error socket: too many open files [#190](https://github.com/turbot/steampipe/issues/190)

## v0.2.0 [2021-02-18]

_What's new?_

- Added support for [connection configuration](https://github.com/turbot/steampipe-plugin-azure/blob/main/docs/index.md#connection-configuration). You may specify azure `tenant_id`, `subscription_id`, `client_id`, `client_secret`, `client_certificate_path`, `client_certificate_password`, `username` and `password` for each connection in a configuration file. You can have multiple azure connections, each configured for a different azure subscription.

_Enhancements_

- Updates
  - Added columns power_state, private_ips and public_ips to azure_compute_virtual_machine table ([#17](https://github.com/turbot/steampipe-plugin-azure/pull/17))

_Bug fixes_

- Breaking changes

  - Renamed earlier `azure_storage_blob` table to `azure_storage_blob_service` ([#7](https://github.com/turbot/steampipe-plugin-azure/pull/7))
  - Renamed earlier `azure_storage_table` table to `azure_storage_table_service` ([#10](https://github.com/turbot/steampipe-plugin-azure/pull/10))
  - Removed columns managed_disk_storage_account_type and os_disk_size_gb from `azure_compute_virtual_machine` table ([#17](https://github.com/turbot/steampipe-plugin-azure/pull/17))
