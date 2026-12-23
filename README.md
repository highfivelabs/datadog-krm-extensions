# datadog-krm-extensions

Kubernetes kinds for the Datadog configuration that Terraform's
`DataDog/datadog` provider manages and Datadog's operators do not. Datadog's official operator manages monitors, dashboards and SLOs (DatadogMonitor, DatadogDashboard, DatadogSLO, DatadogGenericResource) and deploys the Agent.

By the numbers: `DataDog/datadog` is the #17 Terraform provider by downloads
(630,210,450); version 4.30.0 has 178 resources. Operators
cover 5. This repository adds **238 kinds**: 172 standing in for
**177 more** (counting those added on the provider's main since), plus 66 for API
resources without a Terraform type. Each is listed below.

**Readiness: most kinds are proven against a fake Datadog API only.** Every kind passes
create, update, drift repair and delete against a fake built from the same
descriptors (`TestEveryKindOnFake`). Those marked `live` in
`zz_generated.report.md` passed the same against the real API too; treat the
others (`fake`) as untested there until they have.

## How it works

The kinds are generated, not hand-written. `hack/gen/vendor.yaml` pins
Datadog's OpenAPI spec; [krm-rest-runtime](https://github.com/highfivelabs/krm-rest-runtime)'s
generator finds every resource the API exposes in a create/read/update/delete
shape, keeps those that stand in for a Terraform resource in the gap list
(`hack/gen/terraform-gaps.json`), and writes:

- `types.yaml`: per kind, its API calls, path parameters and Terraform equivalents
- `config/crds/`: one CRD per kind, its spec the API's request body
- `zz_generated.report.md`: the full list

The gap inventory records its baseline provider version in `tf_version`.
The `additions_since_tf_version` entries identify later Terraform types
added individually, with the first release that contains each type.

`MetricHistoricalConfiguration` enables historical ingestion for an existing
custom metric named by `spec.id`. Deleting the object disables historical
ingestion. Datadog exposes these operations as a preview API.

One generic manager (`cmd/manager`) runs every kind on krm-rest-runtime's
reconciler: it creates the resource, reads it back every 10 minutes and
puts back anything changed outside Kubernetes, and deletes it with the
object. Spec fields keep Datadog's own names, so the API reference
applies field for field. Path parameters are spec fields too.

Hand corrections to the automatic matching (a Terraform type matched to
the wrong API path, or not matched) are in `vendor.yaml`'s `overrides`.
Calls the vendor spec does not describe the way the generator needs them
are in hand-made OpenAPI supplements, `hack/gen/supplement/`, each citing
its sources (the pinned spec, Datadog's API docs, the Terraform provider's
calls) at the top.

## Install

```sh
kubectl kustomize config/default | KO_DOCKER_REPO=<registry> ko resolve -f - | kubectl apply --server-side -f -
```

Then, in each namespace that manages Datadog, a Secret with
`apiKey`, `appKey` and a Connection named `default`
(`config/samples/connection.yaml`). Objects use it unless
`spec.connectionRef.name` names another. Secret values (tokens, passwords,
secret values) go in a Kubernetes Secret, not the spec:
`spec.secretRefs: {<field>: {name, key}}` fills that body field.

To run only some API groups, install those groups' CRDs from `config/crds`
and pass `--groups` to the manager.

## AI Gateway limits

`AiGatewayBudget` sets spending capacity in microcents over a time window.
`AiGatewayRateLimit` sets per-minute request, token or spend limits. Supply
at least one limit in its attributes. Set `spec.type` to `budgets` for a
budget or `rate-limits` for a rate limit; neither has a default. Use
notification or alert mode to get a signal before enabling blocking or
enforcement. Scope and window fields that Datadog accepts only on create
require a new budget to change.

## Custom OIDC federation

`OidcProvider` registers an issuer and its accepted audiences.
`OidcIdentityMapping` binds matching claims to a Datadog account, while
`OidcIntakeMapping` grants matching workloads access to intake. Set
`attributes.provider_id` on a mapping or resolve it through
`spec.fieldRefs["attributes.provider_id"]` from an `OidcProvider`. Use
exact claim matchers for individual workloads. Datadog's API creates,
reads and deletes these resources. A configuration change requires
deliberate replacement of the affected object.

## Kinds without a Terraform type

66 kinds cover API resources Terraform has no type for (a dash in the table
below). Many of their APIs are marked unstable by Datadog and can change.
What to know before using some of them:

- **Credentials** (`IntegrationOktaAccount`, `IntegrationTemporalCloudAccount`,
  `IntegrationWebAccount`, `IntegrationOciTenancy`,
  `SecurityMonitoringIntegrationConfig`): Datadog never reads them back, so
  they are sent when the spec changes and not compared for drift. Set them
  from a Secret, for example `secretRefs:
  {"attributes.authentication.token": {name, key}}`. Where the CRD requires the
  field in the spec, put a placeholder there: the Secret's value replaces it.
- **Fields fixed at creation.** A change is reported as drift; delete and make
  the object again: a `CaseProject`'s key, a `CaseView`'s project, a
  `DeploymentGateRule`'s type, a `ReportSchedule`'s dashboard, an
  `IncidentRule`'s task and incident type, an `IntegrationJiraIssueTemplate`'s
  account, project and issue type, an `AiGatewayProvider`'s slug and
  connection, an `AiGatewayModelGroup`'s `bindings`, an `AppsecWafPolicy`'s
  `basedOn`, a `Form`'s `anonymous`, `idp_survey` and `single_response`, an
  `Experiment`'s `attributes.protocol_id`, the name of a
  `StaticAnalysisCustomRuleset` or `StaticAnalysisAiRuleset`, and all of a
  `RumTeamOwnershipMapping`.
- **Fields an update requires though a create does not.** Set them from the
  start: `ScorecardCampaign` `status`; `DeploymentGateRule` `dry_run`;
  `AppsecWafPolicy` `isDefault`, `protectionPresets`, `rules` and `scope`.
- **Links.** `RolePermission` gives a role one permission,
  `LogsArchiveReader` lets a role read an archive, and
  `LogsRestrictionQueryRole` puts a role under a restriction query. Deleting
  the object removes the link.
- **Settings.** `IncidentGlobalConfiguration`, `CsmOwnershipConfiguration`,
  `AiGatewayGovernance`, `OrganizationConfigValue`, `SamlConfiguration`,
  `CostAccountFilter`, `RumRemoteConfiguration`, `RumPermanentRetentionFilter`,
  `LlmObsAnnotationLabelSchema`, `ExperimentAnalysisPlan`,
  `FeatureFlagSavedFilter`, `GovernanceNotificationSettings`,
  `GovernanceControlNotificationSettings`, `NdmDeviceTagSet`,
  `NdmInterfaceTagSet` and `CiGithubAccount` change something that already
  exists. Deleting the object leaves it as it is.
- **Tags are the whole set.** `HostTagSet` (the tags people set on a host,
  never those the Agent or an integration reports), `NdmDeviceTagSet` and
  `NdmInterfaceTagSet` replace the tags that are there.
- **Kept unless you say so.** Deleting a `HostTagSet` removes every tag people
  set on the host, including any set before the object. Deleting a `Form` can
  delete the datastore with its responses, and deleting a
  `StaticAnalysisCustomRuleset` or `StaticAnalysisAiRuleset` deletes its rules.
  The object goes only once it is
  annotated `krm.hfl.dev/deletion-policy: delete`, or `abandon` to keep what
  Datadog has.
- **A change publishes.** Creating a `Form` publishes it, and a change to
  `version` publishes a new version. A change to a `StaticAnalysisCustomRule`'s
  or `StaticAnalysisAiRule`'s `last_revision` adds a revision, and so does
  drift repair. `last_revision.is_published` decides whether the rule is live.
- **Base64.** Datadog takes the descriptions of static analysis rules and
  rulesets, and an AI rule's `content`, Base64-encoded. Its examples show a
  custom rule's `arguments`, `code` and `tree_sitter_query` both encoded and
  plain, or plain where it documents Base64; which one it takes was not checked.
- `Experiment` makes and changes the draft; it does not launch, pause or
  conclude it. `CostTagDescription` needs `cloud`, because a delete without it
  removes the tag key's description for every cloud. An `AiGatewayPolicy` is
  for the whole organization, and its `tiers` are sent when the spec changes
  and not compared.
- A `SyntheticsDowntime`'s `timeSlots` are sent when the spec changes and not
  compared: Datadog reads a recurring slot's end back under another name.
- `CaseProject` does not set the project's `settings` or `columns_config`,
  which only an update takes.
- `IntegrationWebAccount` is an account of the web integration
  `spec.integrationName` names; `settings` and `secrets` are that
  integration's own fields. `IntegrationOciTenancy` is named by the tenancy's
  OCID, in `spec.id`. Connect Jira, Google Chat or ServiceNow to Datadog
  first; their kinds use that connection's IDs.

## Kinds

| Kind | Terraform equivalent | Shape | Read |
| --- | --- | --- | --- |
| `action.datadog.hfl.dev/v1alpha1` `ActionConnection` | `datadog_action_connection` | crud | `GET /api/v2/actions/connections/{connection_id}` |
| `action.datadog.hfl.dev/v1alpha1` `ActionExecutionPolicy` | `datadog_action_execution_policy` | crud | `GET /api/v2/actions/execution-policies/{policy_id}` |
| `agentless.datadog.hfl.dev/v1alpha1` `AgentlessScanningAwsScanOptions` | `datadog_agentless_scanning_aws_scan_options` | crud | `GET /api/v2/agentless_scanning/accounts/aws/{account_id}` |
| `agentless.datadog.hfl.dev/v1alpha1` `AgentlessScanningAzureScanOptions` | `datadog_agentless_scanning_azure_scan_options` | crud | `GET /api/v2/agentless_scanning/accounts/azure/{subscription_id}` |
| `agentless.datadog.hfl.dev/v1alpha1` `AgentlessScanningGcpScanOptions` | `datadog_agentless_scanning_gcp_scan_options` | crud | `GET /api/v2/agentless_scanning/accounts/gcp/{project_id}` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayBudget` | `datadog_ai_gateway_budget` | crud | `GET /api/v2/budgets/{id}` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayGovernance` | — | settings | `GET /api/v2/governance` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayModelGroup` | — | crud | `GET /api/v2/model-groups/{id}` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayModelPricing` | — | upsert | `GET /api/v2/providers/{provider_id}/models/{canonical}/pricing` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayPolicy` | — | upsert | `GET /api/v2/policies/{inbound}` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayProvider` | — | crud | `GET /api/v2/providers/{id}` |
| `ai.datadog.hfl.dev/v1alpha1` `AiGatewayRateLimit` | `datadog_ai_gateway_rate_limit` | crud | `GET /api/v2/rate-limits/{id}` |
| `api.datadog.hfl.dev/v1alpha1` `ApiKey` | `datadog_api_key` | crud | `GET /api/v1/api_key/{key}` |
| `apm.datadog.hfl.dev/v1alpha1` `ApmRetentionFilter` | `datadog_apm_retention_filter` | crud | `GET /api/v2/apm/config/retention-filters/{filter_id}` |
| `apm.datadog.hfl.dev/v1alpha1` `ApmRetentionFilterOrder` | `datadog_apm_retention_filter_order` | settings | `GET /api/v2/apm/config/retention-filters` |
| `app.datadog.hfl.dev/v1alpha1` `AppBuilderApp` | `datadog_app_builder_app` | crud | `GET /api/v2/app-builder/apps/{app_id}` |
| `app.datadog.hfl.dev/v1alpha1` `AppKeyRegistration` | `datadog_app_key_registration` | upsert | `GET /api/v2/actions/app_key_registrations/{app_key_id}` |
| `application.datadog.hfl.dev/v1alpha1` `ApplicationKey` | `datadog_application_key` | crud | `GET /api/v2/current_user/application_keys/{app_key_id}` |
| `appsec.datadog.hfl.dev/v1alpha1` `AppsecWafCustomRule` | `datadog_appsec_waf_custom_rule` | crud | `GET /api/v2/remote_config/products/asm/waf/custom_rules/{custom_rule_id}` |
| `appsec.datadog.hfl.dev/v1alpha1` `AppsecWafExclusionFilter` | `datadog_appsec_waf_exclusion_filter` | crud | `GET /api/v2/remote_config/products/asm/waf/exclusion_filters/{exclusion_filter_id}` |
| `appsec.datadog.hfl.dev/v1alpha1` `AppsecWafPolicy` | — | crud | `GET /api/v2/remote_config/products/asm/waf/policies/{policy_id}` |
| `authn.datadog.hfl.dev/v1alpha1` `AuthnMapping` | `datadog_authn_mapping` | crud | `GET /api/v2/authn_mappings/{authn_mapping_id}` |
| `aws.datadog.hfl.dev/v1alpha1` `AwsCurConfig` | `datadog_aws_cur_config` | crud | `GET /api/v2/cost/aws_cur_config/{cloud_account_id}` |
| `aws.datadog.hfl.dev/v1alpha1` `AwsWifIdentityMapping` | `datadog_aws_wif_identity_mapping` | crud | `GET /api/v2/wif/aws/persona_mapping/{persona_mapping_id}` |
| `aws.datadog.hfl.dev/v1alpha1` `AwsWifIntakeMapping` | `datadog_aws_wif_intake_mapping` | crud | `GET /api/v2/wif/aws/intake_mapping/{intake_mapping_id}` |
| `azure.datadog.hfl.dev/v1alpha1` `AzureUcConfig` | `datadog_azure_uc_config` | crud | `GET /api/v2/cost/azure_uc_config/{cloud_account_id}` |
| `case.datadog.hfl.dev/v1alpha1` `CaseAutomationRule` | — | crud | `GET /api/v2/cases/projects/{project_id}/rules/{rule_id}` |
| `case.datadog.hfl.dev/v1alpha1` `CaseProject` | — | crud | `GET /api/v2/cases/projects/{project_id}` |
| `case.datadog.hfl.dev/v1alpha1` `CaseView` | — | crud | `GET /api/v2/cases/views/{view_id}` |
| `child.datadog.hfl.dev/v1alpha1` `ChildOrganization` | `datadog_child_organization` | crud | `GET /api/v2/org` |
| `ci.datadog.hfl.dev/v1alpha1` `CiGithubAccount` | — | settings | `GET /api/v2/ci/github/accounts` (finds `account`) |
| `cloud.datadog.hfl.dev/v1alpha1` `CloudInventorySyncConfig` | `datadog_cloud_inventory_sync_config` | crud | `GET /api/v2/cloudinventoryservice/syncconfigs/{id}` |
| `compliance.datadog.hfl.dev/v1alpha1` `ComplianceCustomFramework` | `datadog_compliance_custom_framework` | crud | `GET /api/v2/cloud_security_management/custom_frameworks/{handle}/{version}` |
| `compliance.datadog.hfl.dev/v1alpha1` `ComplianceResourceEvaluationFilter` | `datadog_compliance_resource_evaluation_filter` | settings | `GET /api/v2/cloud_security_management/resource_filters` |
| `cost.datadog.hfl.dev/v1alpha1` `CostAccountFilter` | — | settings | `GET /api/v2/cost/account_filters/{cloud_account_id}` |
| `cost.datadog.hfl.dev/v1alpha1` `CostBudget` | `datadog_cost_budget` | crud | `GET /api/v2/cost/budget/{budget_id}` |
| `cost.datadog.hfl.dev/v1alpha1` `CostCustomForecast` | `datadog_cost_custom_forecast` | upsert | `GET /api/v2/cost/budget/{budget_id}/custom-forecast` |
| `cost.datadog.hfl.dev/v1alpha1` `CostTagDescription` | — | upsert | `GET /api/v2/cost/tag_descriptions/{tag_key}` |
| `cost.datadog.hfl.dev/v1alpha1` `CostUnitCost` | — | crud | `GET /api/v2/cost/unit_costs/{unit_cost_id}` |
| `csm.datadog.hfl.dev/v1alpha1` `CsmOwnershipConfiguration` | — | settings | `GET /api/v2/csm/ownership/settings` |
| `csm.datadog.hfl.dev/v1alpha1` `CsmThreatsAgentRule` | `datadog_cloud_workload_security_agent_rule`, `datadog_csm_threats_agent_rule` | crud | `GET /api/v2/remote_config/products/cws/agent_rules/{agent_rule_id}` |
| `csm.datadog.hfl.dev/v1alpha1` `CsmThreatsPolicy` | `datadog_csm_threats_policy` | crud | `GET /api/v2/remote_config/products/cws/policy/{policy_id}` |
| `custom.datadog.hfl.dev/v1alpha1` `CustomAllocationRule` | `datadog_custom_allocation_rule` | crud | `GET /api/v2/cost/arbitrary_rule/{rule_id}` |
| `custom.datadog.hfl.dev/v1alpha1` `CustomAllocationRuleOrder` | `datadog_custom_allocation_rules` | settings | `GET /api/v2/cost/arbitrary_rule` |
| `dashboard.datadog.hfl.dev/v1alpha1` `DashboardList` | `datadog_dashboard_list` | crud | `GET /api/v1/dashboard/lists/manual/{list_id}` |
| `dashboard.datadog.hfl.dev/v1alpha1` `DashboardV2` | `datadog_dashboard_json`, `datadog_dashboard_v2` | crud | `GET /api/v1/dashboard/{dashboard_id}` |
| `dataset.datadog.hfl.dev/v1alpha1` `Dataset` | `datadog_dataset` | crud | `GET /api/v2/datasets/{dataset_id}` |
| `datastore.datadog.hfl.dev/v1alpha1` `Datastore` | `datadog_datastore` | crud | `GET /api/v2/actions-datastores/{datastore_id}` |
| `datastore.datadog.hfl.dev/v1alpha1` `DatastoreItem` | `datadog_datastore_item` | upsert | `GET /api/v2/actions-datastores/{datastore_id}/items` |
| `deployment.datadog.hfl.dev/v1alpha1` `DeploymentGateRule` | — | crud | `GET /api/v2/deployment_gates/{gate_id}/rules/{id}` |
| `deployment.datadog.hfl.dev/v1alpha1` `DeploymentGate` | `datadog_deployment_gate` | crud | `GET /api/v2/deployment_gates/{id}` |
| `derived.datadog.hfl.dev/v1alpha1` `DerivedMetric` | `datadog_derived_metric` | crud | `GET /api/v2/metrics/derived-metrics/{metric_name}` |
| `digital.datadog.hfl.dev/v1alpha1` `DigitalExperienceJourney` | — | crud | `GET /api/v2/dem/journeys/{journey_id}` |
| `domain.datadog.hfl.dev/v1alpha1` `DomainAllowlist` | `datadog_domain_allowlist` | settings | `GET /api/v2/domain_allowlist` |
| `downtime.datadog.hfl.dev/v1alpha1` `Downtime` | `datadog_downtime` | crud | `GET /api/v1/downtime/{downtime_id}` |
| `experiment.datadog.hfl.dev/v1alpha1` `Experiment` | — | crud | `GET /api/v2/experiments/{experiment_id}` |
| `experiment.datadog.hfl.dev/v1alpha1` `ExperimentAnalysisPlan` | — | settings | `GET /api/v2/experiments/{experiment_id}/analysis-plan` |
| `experiment.datadog.hfl.dev/v1alpha1` `ExperimentMetricCollection` | — | crud | `GET /api/v2/experiments/metric-collections/{metric_collection_id}` |
| `experiment.datadog.hfl.dev/v1alpha1` `ExperimentMetric` | — | crud | `GET /api/v2/experiments/metrics/{metric_id}` |
| `experiment.datadog.hfl.dev/v1alpha1` `ExperimentSubjectType` | — | crud | `GET /api/v2/experiments/subject-types/{subject_type_id}` |
| `feature.datadog.hfl.dev/v1alpha1` `FeatureFlagEnvironment` | — | crud | `GET /api/v2/feature-flags/environments/{environment_id}` |
| `feature.datadog.hfl.dev/v1alpha1` `FeatureFlagSavedFilter` | — | settings | `GET /api/v2/feature-flags/saved-filters/{saved_filter_id}` |
| `fleet.datadog.hfl.dev/v1alpha1` `FleetSchedule` | `datadog_fleet_schedule` | crud | `GET /api/v2/fleet/schedules/{id}` |
| `form.datadog.hfl.dev/v1alpha1` `Form` | — | crud | `GET /api/v2/forms/{id}` |
| `gcp.datadog.hfl.dev/v1alpha1` `GcpUcConfig` | `datadog_gcp_uc_config` | crud | `GET /api/v2/cost/gcp_uc_config/{cloud_account_id}` |
| `github.datadog.hfl.dev/v1alpha1` `GithubOidcIdentityMapping` | `datadog_github_oidc_identity_mapping` | crud | `GET /api/v2/wif/github/persona_mapping/{persona_mapping_id}` |
| `github.datadog.hfl.dev/v1alpha1` `GithubOidcIntakeMapping` | `datadog_github_oidc_intake_mapping` | crud | `GET /api/v2/wif/github/intake_mapping/{intake_mapping_id}` |
| `governance.datadog.hfl.dev/v1alpha1` `GovernanceControl` | `datadog_governance_control` | settings | `GET /api/v2/governance/control/{detection_type}` |
| `governance.datadog.hfl.dev/v1alpha1` `GovernanceControlNotificationSettings` | — | settings | `GET /api/v2/governance/control/{detection_type}/notification_settings` |
| `governance.datadog.hfl.dev/v1alpha1` `GovernanceNotificationSettings` | — | settings | `GET /api/v2/governance/notification_settings` |
| `host.datadog.hfl.dev/v1alpha1` `HostTagSet` | — | upsert | `GET /api/v1/tags/hosts/{host_name}` |
| `idp.datadog.hfl.dev/v1alpha1` `IdpEntityIntegration` | — | upsert | `GET /api/v2/idp/entity_integrations/{integration_id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentGlobalConfiguration` | — | settings | `GET /api/v2/incidents/config/global/settings` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentNotificationRule` | `datadog_incident_notification_rule` | crud | `GET /api/v2/incidents/config/notification-rules/{id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentNotificationTemplate` | `datadog_incident_notification_template` | crud | `GET /api/v2/incidents/config/notification-templates/{id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentPostmortemTemplate` | `datadog_incident_postmortem_template` | crud | `GET /api/v2/incidents/config/postmortem-templates/{template_id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentRule` | — | crud | `GET /api/v2/incidents/config/rules/{rule_id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentType` | `datadog_incident_type` | crud | `GET /api/v2/incidents/config/types/{incident_type_id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentUserDefinedField` | `datadog_incident_user_defined_field` | crud | `GET /api/v2/incidents/config/user-defined-fields/{field_id}` |
| `incident.datadog.hfl.dev/v1alpha1` `IncidentUserDefinedRole` | `datadog_incident_user_defined_role` | crud | `GET /api/v2/incidents/config/user-defined-roles/{role_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationAwsAccount` | `datadog_integration_aws_account` | crud | `GET /api/v2/integration/aws/accounts/{aws_account_config_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationAwsAccountCcmConfig` | `datadog_integration_aws_account_ccm_config` | upsert | `GET /api/v2/integration/aws/accounts/{aws_account_config_id}/ccm_config` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationAwsEventBridge` | `datadog_integration_aws_event_bridge` | crud | `GET /api/v2/integration/aws/event_bridge` (finds `name`) |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationAzure` | `datadog_integration_azure` | upsert | `GET /api/v1/integration/azure` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationCloudflareAccount` | `datadog_integration_cloudflare_account` | crud | `GET /api/v2/integrations/cloudflare/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationConfluentAccount` | `datadog_integration_confluent_account` | crud | `GET /api/v2/integrations/confluent-cloud/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationConfluentResource` | `datadog_integration_confluent_resource` | crud | `GET /api/v2/integrations/confluent-cloud/accounts/{account_id}/resources/{resource_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationDatabricksAccount` | `datadog_integration_databricks_account` | crud | `GET /api/v2/integration-interfaces/databricks/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationElasticCloudAccount` | `datadog_integration_elastic_cloud_account` | crud | `GET /api/v2/integration-interfaces/elastic-cloud/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationFastlyAccount` | `datadog_integration_fastly_account` | crud | `GET /api/v2/integrations/fastly/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationFastlyService` | `datadog_integration_fastly_service` | crud | `GET /api/v2/integrations/fastly/accounts/{account_id}/services/{service_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationGcp` | `datadog_integration_gcp` | upsert | `GET /api/v1/integration/gcp` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationGcpSts` | `datadog_integration_gcp_sts` | crud | `GET /api/v2/integration/gcp/accounts` (finds `id`) |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationGoogleChatHandle` | — | crud | `GET /api/v2/integration/google-chat/organizations/{organization_binding_id}/organization-handles/{handle_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationGoogleChatTargetAudience` | — | crud | `GET /api/v2/integration/google-chat/organizations/{organization_binding_id}/target-audiences/{target_audience_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationJiraIssueTemplate` | — | crud | `GET /api/v2/integration/jira/issue-templates/{issue_template_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationMsTeamsTenantBasedHandle` | `datadog_integration_ms_teams_tenant_based_handle` | crud | `GET /api/v2/integration/ms-teams/configuration/tenant-based-handles/{handle_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationMsTeamsWorkflowsWebhookHandle` | `datadog_integration_ms_teams_workflows_webhook_handle` | crud | `GET /api/v2/integration/ms-teams/configuration/workflows-webhook-handles/{handle_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationOciTenancy` | — | crud | `GET /api/v2/integration/oci/tenancies/{tenancy_ocid}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationOktaAccount` | — | crud | `GET /api/v2/integrations/okta/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationOpsgenieServiceObject` | `datadog_integration_opsgenie_service_object` | crud | `GET /api/v2/integration/opsgenie/services/{integration_service_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationPagerduty` | `datadog_integration_pagerduty_service_object` | crud | `GET /api/v1/integration/pagerduty/configuration/services/{service_name}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationPagerdutySettings` | `datadog_integration_pagerduty` | settings | `GET /api/v1/integration/pagerduty` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationServicenowTemplate` | — | crud | `GET /api/v2/integration/servicenow/handles/{template_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationSlackChannel` | `datadog_integration_slack_channel` | crud | `GET /api/v1/integration/slack/configuration/accounts/{account_name}/channels/{channel_name}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationSnowflakeAccount` | `datadog_integration_snowflake_account` | crud | `GET /api/v2/integration-interfaces/snowflake/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationTemporalCloudAccount` | — | crud | `GET /api/v2/integration-interfaces/temporal-cloud-openmetrics/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationTwilioAccount` | `datadog_integration_twilio_account` | crud | `GET /api/v2/integration-interfaces/twilio/accounts/{account_id}` |
| `integration.datadog.hfl.dev/v1alpha1` `IntegrationWebAccount` | — | crud | `GET /api/v2/web-integrations/{integration_name}/accounts/{account_id}` |
| `ip.datadog.hfl.dev/v1alpha1` `IpAllowlist` | `datadog_ip_allowlist` | settings | `GET /api/v2/ip_allowlist` |
| `llm.datadog.hfl.dev/v1alpha1` `LlmObsAnnotationLabelSchema` | — | settings | `GET /api/v2/llm-obs/v1/annotation-queues/{queue_id}/label-schema` |
| `llm.datadog.hfl.dev/v1alpha1` `LlmObsCustomEvaluator` | — | upsert | `GET /api/unstable/llm-obs/config/evaluators/custom/{eval_name}` |
| `llm.datadog.hfl.dev/v1alpha1` `LlmObsPatternsConfig` | — | crud | `GET /api/v2/llm-obs/v1/topic-discovery-configs` (finds `id`) |
| `logs.datadog.hfl.dev/v1alpha1` `LogsArchiveReader` | — | assoc | `GET /api/v2/logs/config/archives/{archive_id}/readers` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsArchive` | `datadog_logs_archive` | crud | `GET /api/v2/logs/config/archives/{archive_id}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsArchiveOrder` | `datadog_logs_archive_order` | settings | `GET /api/v2/logs/config/archive-order` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsCustomDestination` | `datadog_logs_custom_destination` | crud | `GET /api/v2/logs/config/custom-destinations/{custom_destination_id}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsCustomPipeline` | `datadog_logs_custom_pipeline` | crud | `GET /api/v1/logs/config/pipelines/{pipeline_id}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsIndex` | `datadog_logs_index` | crud | `GET /api/v1/logs/config/indexes/{name}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsIndexOrder` | `datadog_logs_index_order` | settings | `GET /api/v1/logs/config/index-order` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsIntegrationPipeline` | `datadog_logs_integration_pipeline` | settings | `GET /api/v1/logs/config/pipelines/{pipeline_id}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsMetric` | `datadog_logs_metric` | crud | `GET /api/v2/logs/config/metrics/{metric_id}` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsPipelineOrder` | `datadog_logs_pipeline_order` | settings | `GET /api/v1/logs/config/pipeline-order` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsRestrictionQueryRole` | — | assoc | `GET /api/v2/logs/config/restriction_queries/{restriction_query_id}/roles` |
| `logs.datadog.hfl.dev/v1alpha1` `LogsRestrictionQuery` | `datadog_logs_restriction_query` | crud | `GET /api/v2/logs/config/restriction_queries/{restriction_query_id}` |
| `metric.datadog.hfl.dev/v1alpha1` `MetricMetadata` | `datadog_metric_metadata` | settings | `GET /api/v1/metrics/{metric_name}` |
| `metric.datadog.hfl.dev/v1alpha1` `MetricTagConfiguration` | `datadog_metric_tag_configuration` | upsert | `GET /api/v2/metrics/{metric_name}/tags` |
| `monitor.datadog.hfl.dev/v1alpha1` `MonitorTemplate` | — | crud | `GET /api/v2/monitor/template/{template_id}` |
| `monitor.datadog.hfl.dev/v1alpha1` `Monitor` | `datadog_monitor_json` | crud | `GET /api/v1/monitor/{monitor_id}` |
| `monitor.datadog.hfl.dev/v1alpha1` `MonitorConfigPolicy` | `datadog_monitor_config_policy` | crud | `GET /api/v2/monitor/policy/{policy_id}` |
| `monitor.datadog.hfl.dev/v1alpha1` `MonitorNotificationRule` | `datadog_monitor_notification_rule` | crud | `GET /api/v2/monitor/notification_rule/{rule_id}` |
| `ndm.datadog.hfl.dev/v1alpha1` `NdmDeviceTagSet` | — | settings | `GET /api/v2/ndm/tags/devices/{device_id}` |
| `ndm.datadog.hfl.dev/v1alpha1` `NdmInterfaceTagSet` | — | settings | `GET /api/v2/ndm/tags/interfaces/{interface_id}` |
| `notebook.datadog.hfl.dev/v1alpha1` `Notebook` | — | crud | `GET /api/v1/notebooks/{notebook_id}` |
| `oauth.datadog.hfl.dev/v1alpha1` `OauthClientScopesRestriction` | — | upsert | `GET /api/v2/oauth2/clients/{client_uuid}/scopes_restriction` |
| `observability.datadog.hfl.dev/v1alpha1` `ObservabilityPipeline` | `datadog_observability_pipeline` | crud | `GET /api/v2/obs-pipelines/pipelines/{pipeline_id}` |
| `oidc.datadog.hfl.dev/v1alpha1` `OidcIdentityMapping` | `datadog_oidc_identity_mapping` | crud | `GET /api/v2/wif/oidc/persona_mapping/{persona_mapping_id}` |
| `oidc.datadog.hfl.dev/v1alpha1` `OidcIntakeMapping` | `datadog_oidc_intake_mapping` | crud | `GET /api/v2/wif/oidc/intake_mapping/{intake_mapping_id}` |
| `oidc.datadog.hfl.dev/v1alpha1` `OidcProvider` | `datadog_oidc_provider` | crud | `GET /api/v2/wif/oidc/provider/{provider_id}` |
| `on.datadog.hfl.dev/v1alpha1` `OnCallEscalationPolicy` | `datadog_on_call_escalation_policy` | crud | `GET /api/v2/on-call/escalation-policies/{policy_id}` |
| `on.datadog.hfl.dev/v1alpha1` `OnCallSchedule` | `datadog_on_call_schedule` | crud | `GET /api/v2/on-call/schedules/{schedule_id}` |
| `on.datadog.hfl.dev/v1alpha1` `OnCallTeamRoutingRules` | `datadog_on_call_team_routing_rules` | settings | `GET /api/v2/on-call/teams/{team_id}/routing-rules` |
| `on.datadog.hfl.dev/v1alpha1` `OnCallUserNotificationChannel` | `datadog_on_call_user_notification_channel` | crud | `GET /api/v2/on-call/users/{user_id}/notification-channels/{channel_id}` |
| `on.datadog.hfl.dev/v1alpha1` `OnCallUserNotificationRule` | `datadog_on_call_user_notification_rule` | crud | `GET /api/v2/on-call/users/{user_id}/notification-rules/{rule_id}` |
| `openapi.datadog.hfl.dev/v1alpha1` `OpenapiApi` | `datadog_openapi_api` | settings | `GET /api/v2/apicatalog/api/{id}/openapi` |
| `org.datadog.hfl.dev/v1alpha1` `OrgConnection` | `datadog_org_connection` | crud | `GET /api/v2/org_connections` (finds `id`) |
| `org.datadog.hfl.dev/v1alpha1` `OrgGroup` | `datadog_org_group` | crud | `GET /api/v2/org_groups/{org_group_id}` |
| `org.datadog.hfl.dev/v1alpha1` `OrgGroupMembership` | `datadog_org_group_membership` | crud | `GET /api/v2/org_group_memberships/{org_group_membership_id}` |
| `org.datadog.hfl.dev/v1alpha1` `OrgGroupPolicy` | `datadog_org_group_policy` | crud | `GET /api/v2/org_group_policies/{org_group_policy_id}` |
| `org.datadog.hfl.dev/v1alpha1` `OrgGroupPolicyOverride` | `datadog_org_group_policy_override` | crud | `GET /api/v2/org_group_policy_overrides/{org_group_policy_override_id}` |
| `organization.datadog.hfl.dev/v1alpha1` `OrganizationConfigValue` | — | settings | `GET /api/v2/org_configs/{org_config_name}` |
| `organization.datadog.hfl.dev/v1alpha1` `OrganizationSettings` | `datadog_organization_settings` | settings | `GET /api/v1/org/{public_id}` |
| `powerpack.datadog.hfl.dev/v1alpha1` `Powerpack` | `datadog_powerpack`, `datadog_powerpack_v2` | crud | `GET /api/v2/powerpacks/{powerpack_id}` |
| `reference.datadog.hfl.dev/v1alpha1` `ReferenceTable` | `datadog_reference_table` | crud | `GET /api/v2/reference-tables/tables/{id}` |
| `report.datadog.hfl.dev/v1alpha1` `ReportSchedule` | — | crud | `GET /api/v2/reporting/schedule/{schedule_uuid}` |
| `restriction.datadog.hfl.dev/v1alpha1` `RestrictionPolicy` | `datadog_restriction_policy` | upsert | `GET /api/v2/restriction_policy/{resource_id}` |
| `role.datadog.hfl.dev/v1alpha1` `RolePermission` | — | assoc | `GET /api/v2/roles/{role_id}/permissions` |
| `role.datadog.hfl.dev/v1alpha1` `Role` | `datadog_role` | crud | `GET /api/v2/roles/{role_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumApplication` | `datadog_rum_application` | crud | `GET /api/v2/rum/applications/{id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumArchive` | — | upsert | `GET /api/v2/rum/config/archive/{app_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumExclusionFilter` | `datadog_rum_exclusion_filter` | crud | `GET /api/v2/rum/applications/{app_id}/retention_filters/exclusion/{ef_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumMetric` | `datadog_rum_metric` | crud | `GET /api/v2/rum/config/metrics/{metric_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumOperation` | `datadog_rum_operation` | crud | `GET /api/v2/rum/operations/{rum_operation_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumOperationJourneyLink` | `datadog_rum_operation_journey_link` | crud | `GET /api/v2/rum/operations/strong_links` |
| `rum.datadog.hfl.dev/v1alpha1` `RumPermanentRetentionFilter` | — | settings | `GET /api/v2/rum/applications/{app_id}/retention_filters/permanent/{permanent_rf_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumRemoteConfiguration` | — | settings | `GET /api/v2/remote_config/products/rum/configs/{config_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumReplayPlaylist` | — | crud | `GET /api/v2/rum/replay/playlists/{playlist_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumRetentionFilter` | `datadog_rum_retention_filter` | crud | `GET /api/v2/rum/applications/{app_id}/retention_filters/{rf_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumRetentionFiltersOrder` | `datadog_rum_retention_filters_order` | settings | `GET /api/v2/rum/applications/{app_id}/retention_filters` |
| `rum.datadog.hfl.dev/v1alpha1` `RumRetentionQuota` | `datadog_rum_retention_quota` | upsert | `GET /api/v2/rum/config/retention-quota/{scope_type}/{scope_id}` |
| `rum.datadog.hfl.dev/v1alpha1` `RumTeamOwnershipMapping` | — | crud | `GET /api/v2/rum/config/teams-ownership/mappings/{id}` |
| `saml.datadog.hfl.dev/v1alpha1` `SamlConfiguration` | — | settings | `GET /api/v2/saml_configurations/{saml_config_uuid}` |
| `scorecard.datadog.hfl.dev/v1alpha1` `ScorecardCampaign` | — | crud | `GET /api/v2/scorecard/campaigns/{campaign_id}` |
| `secure.datadog.hfl.dev/v1alpha1` `SecureEmbedDashboard` | `datadog_secure_embed_dashboard` | crud | `GET /api/v2/dashboard/{dashboard_id}/shared/secure-embed/{token}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsDefaultInboxRule` | `datadog_security_findings_default_inbox_rule` | settings | `GET /api/v2/security/findings/automation/default_inbox_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsDueDateRule` | `datadog_security_findings_due_date_rule` | crud | `GET /api/v2/security/findings/automation/due_date_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsDueDateRulesOrder` | `datadog_security_findings_due_date_rules_order` | settings | `GET /api/v2/security/findings/automation/due_date_rules` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsInboxRule` | `datadog_security_findings_inbox_rule` | crud | `GET /api/v2/security/findings/automation/inbox_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsInboxRulesOrder` | `datadog_security_findings_inbox_rules_order` | settings | `GET /api/v2/security/findings/automation/inbox_rules` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsMuteRule` | `datadog_security_findings_mute_rule` | crud | `GET /api/v2/security/findings/automation/mute_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsMuteRulesOrder` | `datadog_security_findings_mute_rules_order` | settings | `GET /api/v2/security/findings/automation/mute_rules` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsSeverityModifierRule` | `datadog_security_findings_severity_modifier_rule` | crud | `GET /api/v2/security/findings/automation/severity_modifier_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsSeverityModifierRulesOrder` | `datadog_security_findings_severity_modifier_rules_order` | settings | `GET /api/v2/security/findings/automation/severity_modifier_rules` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsTicketCreationRule` | `datadog_security_findings_ticket_creation_rule` | crud | `GET /api/v2/security/findings/automation/ticket_creation_rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityFindingsTicketCreationRulesOrder` | `datadog_security_findings_ticket_creation_rules_order` | settings | `GET /api/v2/security/findings/automation/ticket_creation_rules` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringCriticalAsset` | `datadog_security_monitoring_critical_asset` | crud | `GET /api/v2/security_monitoring/configuration/critical_assets/{critical_asset_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringDataset` | — | crud | `GET /api/v2/security_monitoring/datasets/{dataset_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringDefaultRule` | `datadog_security_monitoring_default_rule` | settings | `GET /api/v2/security_monitoring/rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringFilter` | `datadog_security_monitoring_filter` | crud | `GET /api/v2/security_monitoring/configuration/security_filters/{security_filter_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringIntegrationConfig` | — | crud | `GET /api/v2/security_monitoring/configuration/integration_config/{integration_config_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringRule` | `datadog_cloud_configuration_rule`, `datadog_security_monitoring_rule`, `datadog_security_monitoring_rule_json` | crud | `GET /api/v2/security_monitoring/rules/{rule_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityMonitoringSuppression` | `datadog_security_monitoring_suppression` | crud | `GET /api/v2/security_monitoring/configuration/suppressions/{suppression_id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityNotificationRule` | `datadog_security_notification_rule` | crud | `GET /api/v2/security/signals/notification_rules/{id}` |
| `security.datadog.hfl.dev/v1alpha1` `SecurityVulnerabilityNotificationRule` | — | crud | `GET /api/v2/security/vulnerabilities/notification_rules/{id}` |
| `sensitive.datadog.hfl.dev/v1alpha1` `SensitiveDataScannerGroup` | `datadog_sensitive_data_scanner_group` | crud | `GET /api/v2/sensitive-data-scanner/config` (finds `id` in `included`) |
| `sensitive.datadog.hfl.dev/v1alpha1` `SensitiveDataScannerGroupOrder` | `datadog_sensitive_data_scanner_group_order` | settings | `GET /api/v2/sensitive-data-scanner/config` |
| `sensitive.datadog.hfl.dev/v1alpha1` `SensitiveDataScannerRule` | `datadog_sensitive_data_scanner_rule` | crud | `GET /api/v2/sensitive-data-scanner/config` (finds `id` in `included`) |
| `service.datadog.hfl.dev/v1alpha1` `ServiceAccessToken` | `datadog_service_access_token` | crud | `GET /api/v2/service_accounts/{service_account_id}/access_tokens/{token_id}` |
| `service.datadog.hfl.dev/v1alpha1` `ServiceAccount` | `datadog_service_account` | crud | `GET /api/v2/users/{service_account_id}` |
| `service.datadog.hfl.dev/v1alpha1` `ServiceAccountApplicationKey` | `datadog_service_account_application_key` | crud | `GET /api/v2/service_accounts/{service_account_id}/application_keys/{app_key_id}` |
| `service.datadog.hfl.dev/v1alpha1` `ServiceDefinitionYaml` | `datadog_service_definition_yaml` | upsert | `GET /api/v2/services/definitions/{service_name}` |
| `slo.datadog.hfl.dev/v1alpha1` `SloCorrection` | `datadog_slo_correction` | crud | `GET /api/v1/slo/correction/{slo_correction_id}` |
| `software.datadog.hfl.dev/v1alpha1` `SoftwareCatalog` | `datadog_software_catalog` | crud | `GET /api/v2/catalog/entity` |
| `spans.datadog.hfl.dev/v1alpha1` `SpansMetric` | `datadog_spans_metric` | crud | `GET /api/v2/apm/config/metrics/{metric_id}` |
| `static.datadog.hfl.dev/v1alpha1` `StaticAnalysisAiRule` | — | upsert | `GET /api/v2/static-analysis/ai/rulesets/{ruleset_name}/rules/{rule_name}` |
| `static.datadog.hfl.dev/v1alpha1` `StaticAnalysisAiRuleset` | — | crud | `GET /api/v2/static-analysis/ai/rulesets/{id}` |
| `static.datadog.hfl.dev/v1alpha1` `StaticAnalysisCustomRule` | — | upsert | `GET /api/v2/static-analysis/custom/rulesets/{ruleset_name}/rules/{rule_name}` |
| `static.datadog.hfl.dev/v1alpha1` `StaticAnalysisCustomRuleset` | — | crud | `GET /api/v2/static-analysis/custom/rulesets/{id}` |
| `status.datadog.hfl.dev/v1alpha1` `StatusPage` | `datadog_status_page` | crud | `GET /api/v2/statuspages/{page_id}` |
| `status.datadog.hfl.dev/v1alpha1` `StatusPageComponent` | `datadog_status_page_component` | crud | `GET /api/v2/statuspages/{page_id}/components/{component_id}` |
| `status.datadog.hfl.dev/v1alpha1` `StatusPageDegradationTemplate` | `datadog_status_page_degradation_template` | crud | `GET /api/v2/statuspages/{page_id}/degradation_templates/{template_id}` |
| `status.datadog.hfl.dev/v1alpha1` `StatusPageMaintenanceTemplate` | `datadog_status_page_maintenance_template` | crud | `GET /api/v2/statuspages/{page_id}/maintenance_templates/{template_id}` |
| `synthetics.datadog.hfl.dev/v1alpha1` `SyntheticsConcurrencyCap` | `datadog_synthetics_concurrency_cap` | settings | `GET /api/v2/synthetics/settings/on_demand_concurrency_cap` |
| `synthetics.datadog.hfl.dev/v1alpha1` `SyntheticsDowntime` | — | crud | `GET /api/v2/synthetics/downtimes/{downtime_id}` |
| `synthetics.datadog.hfl.dev/v1alpha1` `SyntheticsGlobalVariable` | `datadog_synthetics_global_variable` | crud | `GET /api/v1/synthetics/variables/{variable_id}` |
| `synthetics.datadog.hfl.dev/v1alpha1` `SyntheticsPrivateLocation` | `datadog_synthetics_private_location` | crud | `GET /api/v1/synthetics/private-locations/{location_id}` |
| `synthetics.datadog.hfl.dev/v1alpha1` `SyntheticsSuite` | `datadog_synthetics_suite` | crud | `GET /api/v2/synthetics/suites/{public_id}` |
| `tag.datadog.hfl.dev/v1alpha1` `TagIndexingRule` | `datadog_tag_indexing_rule` | crud | `GET /api/v2/metrics/tag-indexing-rules/{id}` |
| `tag.datadog.hfl.dev/v1alpha1` `TagIndexingRuleExemption` | `datadog_tag_indexing_rule_exemption` | upsert | `GET /api/v2/metrics/{metric_name}/tag-indexing-rule-exemptions` |
| `tag.datadog.hfl.dev/v1alpha1` `TagIndexingRuleOrder` | `datadog_tag_indexing_rule_order` | settings | `GET /api/v2/metrics/tag-indexing-rules` |
| `tag.datadog.hfl.dev/v1alpha1` `TagPipelineRuleset` | `datadog_tag_pipeline_ruleset` | crud | `GET /api/v2/tags/enrichment/{ruleset_id}` |
| `tag.datadog.hfl.dev/v1alpha1` `TagPipelineRulesetOrder` | `datadog_tag_pipeline_rulesets` | settings | `GET /api/v2/tags/enrichment` |
| `tag.datadog.hfl.dev/v1alpha1` `TagRule` | `datadog_tag_rule` | crud | `GET /api/v2/governance/tag_rules/{rule_id}` |
| `team.datadog.hfl.dev/v1alpha1` `Team` | `datadog_team` | crud | `GET /api/v2/team/{team_id}` |
| `team.datadog.hfl.dev/v1alpha1` `TeamConnection` | `datadog_team_connection` | crud | `GET /api/v2/team/connections` (finds `id`) |
| `team.datadog.hfl.dev/v1alpha1` `TeamHierarchyLinks` | `datadog_team_hierarchy_links` | crud | `GET /api/v2/team-hierarchy-links/{link_id}` |
| `team.datadog.hfl.dev/v1alpha1` `TeamLink` | `datadog_team_link` | crud | `GET /api/v2/team/{team_id}/links/{link_id}` |
| `team.datadog.hfl.dev/v1alpha1` `TeamMembership` | `datadog_team_membership` | crud | `GET /api/v2/team/{team_id}/memberships` (finds `relationships.user.data.id`) |
| `team.datadog.hfl.dev/v1alpha1` `TeamNotificationRule` | `datadog_team_notification_rule` | crud | `GET /api/v2/team/{team_id}/notification-rules/{rule_id}` |
| `team.datadog.hfl.dev/v1alpha1` `TeamPermissionSetting` | `datadog_team_permission_setting` | settings | `GET /api/v2/team/{team_id}/permission-settings` (finds `attributes.action`) |
| `team.datadog.hfl.dev/v1alpha1` `TeamSync` | `datadog_team_sync` | upsert | `GET /api/v2/team/sync` |
| `user.datadog.hfl.dev/v1alpha1` `User` | `datadog_user` | crud | `GET /api/v2/users/{user_id}` |
| `user.datadog.hfl.dev/v1alpha1` `UserRole` | `datadog_user_role` | assoc | `GET /api/v2/roles/{role_id}/users` |
| `webhook.datadog.hfl.dev/v1alpha1` `Webhook` | `datadog_webhook` | crud | `GET /api/v1/integration/webhooks/configuration/webhooks/{webhook_name}` |
| `webhook.datadog.hfl.dev/v1alpha1` `WebhookCustomVariable` | `datadog_webhook_custom_variable` | crud | `GET /api/v1/integration/webhooks/configuration/custom-variables/{custom_variable_name}` |
| `webhook.datadog.hfl.dev/v1alpha1` `WebhookOauth2ClientCredentials` | `datadog_webhook_oauth2_client_credentials` | crud | `GET /api/v2/integration/webhooks/configuration/auth-method/oauth2-client-credentials/{auth_method_id}` |
| `workflow.datadog.hfl.dev/v1alpha1` `WorkflowAutomation` | `datadog_workflow_automation` | crud | `GET /api/v2/workflows/{workflow_id}` |


Kinds read from a list (the API has no GET for one item) find the item in
the list's first page, as the "finds" column says: `TeamMembership` asks
for 100 members a page, so a team with more members than that may not
show the one it looks for. `IntegrationGcpSts` needs the organization's
Datadog delegate service account, which the Terraform provider makes
before each create (`POST /api/v2/integration/gcp/sts_delegate`, once per
organization, also made by setting up the GCP integration in Datadog).

`SensitiveDataScannerGroup` and `SensitiveDataScannerRule` send
`{"meta": {}}` beside `data` on every write, and as their DELETE's body.
`CostBudget` is created and replaced by `PUT /api/v2/cost/budget`, the
budget's ID in `data.id` once it has one. Deleting a `SyntheticsSuite` is a
`POST /api/v2/synthetics/suites/bulk-delete` naming it. `IntegrationAzure`
and `IntegrationGcp` (the v1 integrations) have no item path: each is named
by `spec.tenant_name` or `spec.project_id` on the collection, made by a
POST, found in the GET's list, changed by a PUT and removed by a DELETE
whose body names it.

## Not covered

<!-- BEGIN generated: not covered (krmgen.py, from vendor.yaml hardBlocks and draftNotes) -->
2 of the 179 Terraform gap types have no kind: 2 are not built (`hardBlocks` in `hack/gen/vendor.yaml`).

| Terraform | Status | Why |
| --- | --- | --- |
| `datadog_integration_aws_external_id` | not built | Not a resource (nothing to read back or delete): generates a new external ID; an action, not an object. |
| `datadog_saml_idp_metadata` | not built | Not a resource (nothing to read back or delete): uploads IdP metadata; an action. |
<!-- END generated: not covered -->

## Kinds with a limit worth knowing

- `ChildOrganization` makes a child organization (`POST /api/v1/org`) and
  reads it among the caller's managed organizations (`GET /api/v2/org`,
  found in `included` by `attributes.public_id`), which the parent's keys
  answer; the provider never reads one back. Nothing deletes an
  organization (Datadog support does): deleting the object leaves it. Its
  name cannot be changed (a new name is a new organization). The API and
  application keys the create answers (`api_key.key`,
  `application_key.hash`) go to `spec.writeSecretRef`, answered only then.
  `config/rbac` does not let the manager write Secrets, so it may only list
  and watch this kind: it is refused when it reads an object, and calls
  nothing in Datadog. The object gets no new status; only the manager's log
  says why. To use it, add `create` and `update` to the role's
  Secrets rule and run `hack/gen/rbac.py .`. If your own role already lets
  the manager run this kind, do that before you take this one, or an object
  you delete stays until you remove its finalizer.
- `DatastoreItem` is one item of a datastore, named by `item_key`; each call
  builds its own body from the spec: added with `POST .../items/bulk`
  (`values: [value]`, failing on a conflict), changed with `PATCH .../items`
  (`item_changes.ops_set: value`), removed with `DELETE .../items`, read
  with `?item_key=`. Its `value` holds the datastore's primary key column.

- `LogsIntegrationPipeline`, `SecurityMonitoringDefaultRule` and
  `SecurityFindingsDefaultInboxRule` are objects Datadog makes: each names
  one by its ID (as the provider must import it) and sets what may change
  (whether it is on; a default rule's custom name, message and filters).
  Deleting the object leaves it. `SecurityMonitoringDefaultRule` does not
  set the provider's case notifications, query extensions, options or
  custom tags. `SecurityFindingsDefaultInboxRule`'s `enabled` is the string
  `"true"` or `"false"`, the call (`.../enable`, `.../disable`) it makes.
- `TeamSync` is one configuration per source; deleting the object pauses
  it (`frequency: paused`), as the provider does.
- `CloudInventorySyncConfig` is read back in another form than written, so
  its settings are sent when the spec changes, not compared.
- `SoftwareCatalog` and `ServiceDefinitionYaml` take the entity or
  definition as fields (JSON), where the provider takes YAML text; a
  software catalog entity needs `metadata.namespace` (Datadog's default is
  `default`).

- The `*Order` kinds (and `CustomAllocationRuleOrder`, `TagPipelineRulesetOrder`
  for `datadog_custom_allocation_rules` and `datadog_tag_pipeline_rulesets`)
  hold the order of other objects: their spec lists the objects' IDs, read
  back from the objects' list and written whole by the reorder call.
  Deleting one leaves the order as it is, as the provider does. Most take
  every object's ID, as the API does; `CustomAllocationRuleOrder` and
  `TagPipelineRulesetOrder` take those they order first and keep the others
  after them, as the provider does by default (its
  `override_ui_defined_resources`, which deletes the others, is not covered).
- `UserRole` is a link: its spec is the role (`roleID`) and the user (`id`,
  `type: users`); it is looked for in the role's first 100 users.
- `RumOperationJourneyLink` sets the link's `status` as the spec says (the
  provider always confirms it); a link that exists already as a draft is not
  taken over.
- `ComplianceCustomFramework` is named by its `attributes.handle` and
  `attributes.version` (the path `.../{handle}/{version}`): to change
  either, delete the object and make a new one.

## For agents (MCP)

`cmd/mcp` serves this repository's kinds over the Model Context Protocol
(stdio), from `types.yaml`, `config/crds` and the live tests' records.
`.mcp.json` registers it, so an agent session opened in this repository
has it without setup. Elsewhere, run it from the repository root:

```sh
go run ./cmd/mcp
```

Its tools: `list_kinds`, `find_kinds_for_terraform`, `describe_kind` (every
field, the REST calls, the live record), `example` (the live-tested spec
where there is one), `validate_manifest` (the CRD schema, as the API server
checks it) and `plan_on_fake` (the controller run against the fake API,
with every REST call it makes). Nothing it does reaches the real API.
krm-rest-runtime's README ("For agents") has the details.

## Regenerate

```sh
hack/gen/generate.sh   # needs python3 + pyyaml, and krm-rest-runtime beside this repo
go test ./...
```
