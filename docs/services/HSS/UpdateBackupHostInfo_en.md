# UpdateBackupHostInfo

This API is used to add or modify a remote backup server.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/wtp/backup-hosts`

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
  --backup_dir
    required    string    body    **Definition**
    Backup path
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --backup_host_ip
    required    string    body    **Definition**
    Backup server IP address
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --backup_host_port
    required    integer    body    **Definition**
    Backup server port
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 65535**Default Value**N/A
  --host_id
    required    string    body    **Definition**
    ID of the remote backup server. If the backup server does not exist, it will be added. If the backup server exists, it will be modified.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS UpdateBackupHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateBackupHostInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backup_dir": "value",
    "backup_host_ip": "value",
    "backup_host_port": 1,
    "host_id": "value"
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
hcloud HSS UpdateBackupHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
