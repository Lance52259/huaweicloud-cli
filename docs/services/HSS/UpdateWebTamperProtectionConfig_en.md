# UpdateWebTamperProtectionConfig

This API is used to modify a WTP configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/webtamper/protection-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --protection_config_id
    required    string    body    **Definition**
    Protection configuration ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Web tamper protection type.
    **Constraints**
    N/A
    **Range**
    - **container_wtp**: container WTP
    
    **Default Value**
    N/A
  --container_wtp_info.cluster_label_list.[N].key
    optional    string    body    **Definition**
    Key name of the cluster resource tag.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_wtp_info.cluster_label_list.[N].value
    optional    string    body    **Definition**
    Value of a cluster resource tag.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --exclude_file_types.[N]
    optional    array<string>    body    **Definition**
    Excluded file types.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 32 characters.
    **Default Value**
    N/A
  --monitor_process
    optional    boolean    body    **Definition**
    Whether to monitor processes to check for tampering.
    **Constraints**
    N/A
    **Range**
    - **true**: Monitor tampering processes.
    - **false**: Do not monitor tampering processes.
    **Default Value**
    true
  --privileged_child
    optional    boolean    body    **Definition**
    Whether the subprocess of a privileged process still has privileges.
    **Constraints**
    This parameter is valid only when **monitor_process** is set to **true**. (If no process monitoring is performed, privileged processes cannot be checked.)
    **Range**
    - **true**: The subprocess of a privileged process is still a privileged process.
    - **false**: The subprocess of a privileged process is no longer a privileged process.
    **Default Value**
    false
  --privileged_process_list.[N]
    optional    array<string>    body    **Definition**
    Privileged process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_directory_info_list.[N].backup_directory
    optional    string    body    **Definition**
    Backup directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_directory_info_list.[N].exclude_child_directory_list.[N]
    optional    array<string>    body    **Definition**
    Subdirectories to be excluded.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_directory_info_list.[N].exclude_file_list.[N]
    optional    array<string>    body    **Definition**
    Subfiles to be excluded.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_directory_info_list.[N].protect_directory
    optional    string    body    **Definition**
    Protected directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_mode
    optional    string    body    **Definition**
    Protection mode.
    **Constraints**
    N/A
    **Range**
    - **alarm**: alarm mode
    - **block**: blocking mode
    **Default Value**
    alarm
```

## Examples

1. Run `hcloud HSS UpdateWebTamperProtectionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateWebTamperProtectionConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "container_wtp_info": {
      "cluster_label_list": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "exclude_file_types": [
      {}
    ],
    "monitor_process": true,
    "privileged_child": true,
    "privileged_process_list": [
      {}
    ],
    "protect_directory_info_list": [
      {
        "backup_directory": "value",
        "exclude_child_directory_list": [
          {}
        ],
        "exclude_file_list": [
          {}
        ],
        "protect_directory": "value"
      }
    ],
    "protect_mode": "value",
    "protection_config_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateWebTamperProtectionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
