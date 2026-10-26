# BatchShowUpgradeCandidateVersions

This API is used to query the available upgrade types and versions that instances can be upgraded to in batches.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/db-upgrade/candidate-versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --instance_ids.[N]
    optional    array<string>    body    **Definition**:
    Instance IDs. Obtain the IDs of the instances that the parameter template can be applied to by referring to [Querying Instances That a Parameter Template Can Be Applied To](#EN-US_TOPIC_0000002014026293).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss BatchShowUpgradeCandidateVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss BatchShowUpgradeCandidateVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss BatchShowUpgradeCandidateVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  target_version
    string    **Definition**:
    Target version. The target version is only returned when the instance is in the rolling upgrade phase, or no information is returned.
    **Constraints**:
    N/A
    **Range**:
    Minimum length: 0  Maximum characters: 1000
    **Default Value**:
    N/A
  upgrade_candidate_versions.[N]
    array<string>    **Definition**:
    Versions that can be upgraded, including major and minor versions.  Minimum length: 0  Maximum characters: 1000  Array length: 0 to 1000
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
    true: The patch is related to backups.  false: The patch is not related to backups.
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
    true: The patch is related to backups.  false: The patch is not related to backups.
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
  "upgrade_candidate_versions": [
    "V2.0-8.100.0",
    "V2.0-8.101.0"
  ],
  "upgrade_type_list": [
    {
      "enable": true,
      "upgrade_action_list": [
        {
          "enable": true,
          "upgrade_action": "upgradeAutoCommit"
        }
      ],
      "upgrade_type": "inplace"
    },
    {
      "enable": false,
      "upgrade_type": "grey"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
