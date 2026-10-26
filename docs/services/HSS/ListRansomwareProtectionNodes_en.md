# ListRansomwareProtectionNodes

This API is used to query the list of servers protected against ransomware. This API needs to be used together with Cloud Backup and Recovery (CBR). Ensure the site has CBR before using ransomware-related APIs.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ransomware/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    The agent statuses are as follows:
    - **installed**
    - **online**: The agent has been installed and connected to the HSS cloud protection center.
    - **offline**: The agent has been installed, but is disconnected from the HSS cloud protection center.
    - **install_failed**: An error or problem occurred, leading to an installation failure.
    - **installing**: The agent is being installed.
    - **not_installed**: The agent has not been installed on a server.
    To filter agents in all the states except **online**, set the filter to **not_online** (used as a query condition only).
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --group_id
    optional    string    query    Server group ID
  --group_name
    optional    string    query    Server group name
  --host_id
    optional    string    query    Server ID
  --host_ip
    optional    string    query    Server EIP.
  --host_name
    optional    string    query    Server name
  --host_status
    optional    string    query    Server status. Its value can be:
      - If no parameter is transferred, it indicates all items.
      - **ACTIVE**
      - **SHUTOFF**
  --last_days
    optional    integer    query    Number of days in the query time range. The value ranges from 1 to 30. If this parameter is not specified, one day is queried by default.
  --os_type
    optional    string    query    OS type. Its value can be:
      - Linux
      - Windows
  --policy_id
    optional    string    query    Protection policy ID
  --policy_name
    optional    string    query    Protection policy name
  --private_ip
    optional    string    query    Server private IP address
  --protect_policy_name
    optional    string    query    Ransomware protection policy name
  --ransom_protection_status
    optional    string    query    Ransomware protection status. The options are as follows:
      - closed
      - opened
      - opening
      - closing
      - protect_failed
      - protect_degraded
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRansomwareProtectionNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRansomwareProtectionNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "host_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "policy_name": "value",
    "private_ip": "value",
    "protect_policy_name": "value",
    "ransom_protection_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRansomwareProtectionNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_ip
    string    **Definition**
    EIP.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].os_type
    string    **Definition**
    OS type.
    **Range**
    The options are as follows:
      - **Linux**
      - **Windows**
  data_list.[N].os_name
    string    **Definition**
    System name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    The options are as follows:
      - **ACTIVE**: running
      - **SHUTOFF**: shut down
  data_list.[N].ransom_protection_status
    string    **Definition**
    Ransomware prevention status.
    **Range**
    The options are as follows:
      - **closed**: protection disabled
      - **opened**: protected
      - **opening**: being enabled
      - **closing**: being disabled
      - **protect_failed**: protection failed
      - **protect_degraded**: protection degraded
  data_list.[N].ransom_protection_fail_reason
    string    **Definition**
    Ransomware protection failure cause.
    **Range**
    The options are as follows:
      - **driver_load_failed**: Driver loading failed.
      - **protect_interrupted**: Protection interrupted.
      - **decoy_deploy_totally_failed**: All honeypots failed to be deployed.
      - **decoy_deploy_partially_failed**: Some honeypots failed to be deployed.
  data_list.[N].failed_decoy_dir
    string    **Definition**
    Directory where honeypot protection failed. (This parameter has a value only if certain honeypots failed to be deployed.)
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].agent_version
    string    **Definition**
    Agent version.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    The options are as follows:
    - **closed**: not protected
    - **opened**: protected
  data_list.[N].group_id
    string    **Definition**
    Server group ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].protect_policy_id
    string    **Definition**
    Protection policy ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].protect_policy_name
    string    **Definition**
    Protection policy name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].backup_error.error_code
    integer    **Definition**
    Error code.
    **Range**
    The options are as follows:
      - **0**: No error information.
      - **1**: Backup cannot be enabled because another vault has been bound.
      - **2**: The number of backup vaults exceeds the upper limit.
      - **3**: An exception occurs when the CBR API is called.
  data_list.[N].backup_error.error_description
    string    **Definition**
    Error message.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].backup_protection_status
    string    **Definition**
    Whether to enable backup.
    **Range**
    The options are as follows:
      - **failed_to_turn_on_backup**: Backup cannot be enabled.
      - **closed**
      - **opened**
  data_list.[N].count_protect_event
    integer    **Definition**
    Number of protection events.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].count_backuped
    integer    **Definition**
    Number of existing backups.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
      - **installed** The **installed** statuses include the following:
      - **online**: The agent has been installed and connected to the HSS cloud protection center.
      - **offline**: The agent has been installed, but is disconnected from the HSS cloud protection center.
      - **install_failed**: An error or problem occurred, leading to an installation failure.
      - **installing**: The agent is being installed.
      - **not_installed**: The agent has not been installed on a server.
  data_list.[N].version
    string    **Definition**
    Enabled HSS edition.
       **Range**
    The options are as follows:
      - **hss.version.null**: none
      - **hss.version.basic**: basic edition
      - **hss.version.advanced**: professional edition
      - **hss.version.enterprise**: enterprise edition
      - **hss.version.premium**: premium edition
      - **hss.version.wtp**: WTP edition
      - hss.version.container.enterprise: container edition
  data_list.[N].host_source
    string    **Definition**
    Server type.
    **Range**
    The options are as follows:
      - **ecs**: ECS
      - **outside**: on-premises server
      - **workspace**: cloud desktop
  data_list.[N].vault_id
    string    **Definition**
    Vault ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vault_name
    string    **Definition**
    Vault name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vault_size
    integer    **Definition**
    Total capacity, in GB
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].vault_used
    integer    **Definition**
    Used capacity, in MB.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].vault_allocated
    integer    **Definition**
    Allocated bound server capacity, in GB.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].vault_charging_mode
    string    **Definition**
    Vault creation mode.
    **Range**
    The options are as follows:
    - **post_paid**: pay-per-use
    - **pre_paid**: yearly/monthly
  data_list.[N].vault_status
    string    **Definition**
    Vault status.
    **Range**
    The options are as follows:
      - **available**
      - **lock**
      - **frozen**
      - **deleting**
      - **error**
  data_list.[N].backup_policy_id
    string    **Definition**
    Backup policy ID. If this parameter is left blank, the backup policy is not bound. If this parameter has a value, check whether the backup policy is enabled based on the **backup_policy_enabled** field.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].backup_policy_name
    string    **Definition**
    Backup policy name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].backup_policy_enabled
    boolean    **Definition**
    Whether the policy is enabled.
    **Range**
    The options are as follows:
      - **true**: The policy is enabled.
      - **false**: The policy is disabled.
  data_list.[N].resources_num
    integer    **Definition**
    Number of bound servers.
    **Range**
    Value range: 0 to 2,097,152
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "agent_status": "online",
      "backup_error": {
        "error_code": 1,
        "error_description": "Backup cannot be enabled because another vault has been bound."
      },
      "backup_protection_status": "failed_to_turn_on_backup",
      "count_backuped": 0,
      "count_protect_event": 0,
      "group_id": "7c659ea3-006f-4687-9f1c-6d975d955f37",
      "group_name": "333",
      "host_id": "caa958ad-a481-4d46-b51e-6861b8864515",
      "host_ip": "100.85.119.68",
      "host_name": "Euler",
      "host_status": "ACTIVE",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "private_ip": "100.85.123.9",
      "protect_policy_id": "0253edfd-30e7-439d-8f3f-17c54c99706",
      "protect_policy_name": "tst",
      "protect_status": "opened",
      "ransom_protection_status": "opened"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
