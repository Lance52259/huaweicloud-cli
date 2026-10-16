# ShowUpgradeCandidateVersionsDetails

This API is used to query versions that a DB instance can be upgraded to.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/db-upgrade/candidate-versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowUpgradeCandidateVersionsDetails --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  upgrade_type_list.[N].upgrade_type
    string    **Definition**:
    Upgrade type.
    **Constraints**:
    N/A
    **Range**:
    grey: Gray upgrade  inplace: In-place upgrade  hotfix: Hot patch update
    **Default Value**:
    N/A
  upgrade_type_list.[N].enable
    boolean    **Definition**:
    Check if the upgrade type is available.
    **Constraints**:
    N/A
    **Range**:
    true: yes.  false: no.
    **Default Value**:
    N/A
  upgrade_type_list.[N].upgrade_action_list.[N].upgrade_action
    string    **Definition**:
    Upgrade action.
    **Constraints**:
    N/A
    **Range**:
    upgrade: Upgrade  upgradeAutoCommit: Auto-commit  commit: Commit  rollback: Rollback
    **Default Value**:
    N/A
  upgrade_type_list.[N].upgrade_action_list.[N].enable
    boolean    **Definition**:
    Check if the upgrade type is available.
    **Constraints**:
    N/A
    **Range**:
    true: yes.  false: no.
    **Default Value**:
    N/A
  upgrade_type_list.[N].is_parallel_upgrade
    boolean    **Definition**:
    Whether intra-AZ parallel upgrade is supported.
    **Constraints**:
    N/A
    **Range**:
    true: The current instance is in the rolling upgrade phase of the gray upgrade. The intra-AZ parallel upgrade is supported. Once this parameter is configured, it cannot be changed later.  false: The current instance is being upgraded. The intra-AZ parallel upgrade is not supported. Once this parameter is configured, it cannot be changed later.  null: The current instance is not in the upgrade process.
    **Default Value**:
    N/A
  rollback_enabled
    boolean    **Definition**:
    Whether rollback is supported.
    **Constraints**:
    N/A
    **Range**:
    true: Rollback is supported.  false: Rollback is not supported.
    **Default Value**:
    N/A
  source_version
    string    **Definition**:
    Source instance version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  target_version
    string    **Definition**:
    Target version that the instance will be upgraded to.
    **Constraints**:
    N/A
    **Range**:
    Target version. The target version is only returned when the instance is in the rolling upgrade phase, or no information is returned.
    **Default Value**:
    N/A
  roll_upgrade_progress.upgraded_dn_group_numbers
    string    **Definition**:
    Number of shards that have been upgraded.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roll_upgrade_progress.total_dn_group_numbers
    string    **Definition**:
    Total number of shards.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roll_upgrade_progress.not_fully_upgraded_az
    string    **Definition**:
    AZs that have not been upgraded. Multiple AZs are separated by commas (,). For instances in the independent deployment, null is returned.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roll_upgrade_progress.already_upgraded_az
    string    **Definition**:
    AZs that have been upgraded. Multiple AZs are separated by commas (,). For instances in the independent deployment, null is returned.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  roll_upgrade_progress.az_description_map.{*}
    string    **Definition**:
    AZ description. The key is the AZ ID, and the value is the corresponding AZ description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  upgrade_candidate_versions.[N]
    array<string>    **Definition**:
    Versions that can be upgraded to, including minor and major versions. An empty array is returned during a rolling upgrade.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_upgrade_candidate_versions.[N]
    array<string>    **Definition**:
    Hot patch versions that can be updated. An empty array is returned during a rolling upgrade.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_rollback_candidate_versions.[N]
    array<string>    **Definition**:
    Hot patch versions that can be rolled back. An empty array is returned during a rolling upgrade.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_upgrade_infos.[N].version
    string    **Definition**:
    Hot patch version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_upgrade_infos.[N].common_patch
    string    **Definition**:
    Patch type.
    **Constraints**:
    N/A
    **Range**:
    common: common patch  certain: custom patch
    **Default Value**:
    N/A
  hotfix_upgrade_infos.[N].backup_sensitive
    boolean    **Definition**:
    Whether the patch is related to backups.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_upgrade_infos.[N].descripition
    string    **Definition**:
    Description of the patch.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_rollback_infos.[N].version
    string    **Definition**:
    Hot patch version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_rollback_infos.[N].common_patch
    string    **Definition**:
    Patch type.
    **Constraints**:
    N/A
    **Range**:
    common: common patch  certain: custom patch
    **Default Value**:
    N/A
  hotfix_rollback_infos.[N].backup_sensitive
    boolean    **Definition**:
    Whether the patch is related to backups.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  hotfix_rollback_infos.[N].descripition
    string    **Definition**:
    Description of the patch.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hotfix_rollback_candidate_versions": [],
  "hotfix_rollback_infos": [],
  "hotfix_upgrade_candidate_versions": [],
  "hotfix_upgrade_infos": [],
  "roll_upgrade_progress": {
    "already_upgraded_az": "",
    "az_description_map": {
      "cn-southwest-244a": "az1",
      "cn-southwest-244b": "az2",
      "cn-southwest-244c": "az3"
    },
    "not_fully_upgraded_az": "cn-southwest-244a,cn-southwest-244b,cn-southwest-244c"
  },
  "rollback_enabled": false,
  "target_version": "V2.0-8.102.0",
  "upgrade_candidate_versions": [],
  "upgrade_type_list": [
    {
      "enable": true,
      "is_parallel_upgrade": null,
      "upgrade_action_list": [
        {
          "enable": false,
          "upgrade_action": "commit"
        },
        {
          "enable": false,
          "upgrade_action": "rollback"
        },
        {
          "enable": false,
          "upgrade_action": "upgrade"
        },
        {
          "enable": false,
          "upgrade_action": "upgradeAutoCommit"
        }
      ],
      "upgrade_type": "grey"
    },
    {
      "enable": false,
      "is_parallel_upgrade": null,
      "upgrade_action_list": null,
      "upgrade_type": "hotfix"
    },
    {
      "enable": true,
      "is_parallel_upgrade": null,
      "upgrade_action_list": [
        {
          "enable": false,
          "upgrade_action": "commit"
        }
      ],
      "upgrade_type": "inplace"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
