# ChangeVulStatus

This API is used to change the status of a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/vulnerability/status`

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
  --operate_type
    required    string    body    **Definition**
    Type of operation performed on a vulnerability
    **Constraints**
    N/A
    **Range**
    - **ignore**: Ignore
    - **not_ignore**: unignore
    - **immediate_repair**: fix
    - **manual_repair**: manual fix
    - **verify**: Verify
    - **add_to_whitelist**: add to whitelist
    
    **Default Value**
    N/A
  --backup_info_id
    optional    string    body    **Definition**
    It specifies the ID of the backup information corresponding to the vulnerability handling operation. If this parameter is not specified, the backup is not performed.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --custom_backup_hosts.[N].backup_name
    optional    string    body    **Definition**
    Backup name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --custom_backup_hosts.[N].host_id
    optional    string    body    **Definition**
    Host ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --custom_backup_hosts.[N].vault_id
    optional    string    body    **Definition**
    Repository ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --data_list.[N].host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --data_list.[N].vul_id
    optional    string    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --host_data_list.[N].host_id
    optional    string    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --host_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --remark
    optional    string    body    **Definition**
    Operation description.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --select_type
    optional    string    body    **Definition**
    Type of all vulnerabilities to be handled.
    **Constraints**
    This parameter is required only when all vulnerabilities need to be handled.
    **Range**
    - **all_vul**: All the vulnerabilities of the specified type are handled.
    - **all_host**: The vulnerabilities of all servers are handled.
    
    **Default Value**
    N/A
  --type
    optional    string    body    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerabilities
    - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
    
    **Default Value**
    linux_vul
```

## Examples

1. Run `hcloud HSS ChangeVulStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeVulStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backup_info_id": "value",
    "custom_backup_hosts": [
      {
        "backup_name": "value",
        "host_id": "value",
        "vault_id": "value"
      }
    ],
    "data_list": [
      {
        "host_id_list": [
          {}
        ],
        "vul_id": "value"
      }
    ],
    "host_data_list": [
      {
        "host_id": "value",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "operate_type": "value",
    "remark": "value",
    "select_type": "value",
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
hcloud HSS ChangeVulStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
