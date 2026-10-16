# ShowVulBackupStatistics

This API is used to query backup statistics of the servers where vulnerabilities were handled.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/backup-statistics`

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
  --select_type
    optional    string    body    **Definition**
    All vulnerabilities are selected. The priority of this parameter is higher than that of **data_list** and **host_data_list**.
    **Constraints**
    N/A
    **Range**
    
    - **all_vul**: Select all vulnerabilities.
    - **all_host**: Select all server vulnerabilities.
    **Default Value**
    N/A
  --type
    optional    string    body    **Definition**
    Vulnerability type. This parameter is required when **select_type** is set to **all_vul**.
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerability
    - **windows_vul**: Windows vulnerability
    - **web_cms**: Web-CMS vulnerability
    - **app_vul**: application vulnerability
    - **urgent_vul**: emergency vulnerability
    **Default Value**
    linux_vul
```

## Examples

1. Run `hcloud HSS ShowVulBackupStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowVulBackupStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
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
hcloud HSS ShowVulBackupStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_info_id
    string    **Definition**
    ID of the backup information about the vulnerability handling
    **Range**
    Length: 1 to 128 characters
  backup_host_num
    integer    **Definition**
    Number of servers that can be backed up for vulnerability handling
    **Range**
    Length: 0 to 1000000 characters
  unable_backup_host_num
    integer    **Definition**
    Number of servers that cannot be backed up for vulnerability handling
    **Range**
    Length: 0 to 1000000 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_host_num": 2,
  "backup_info_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "unable_backup_host_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
