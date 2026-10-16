# DownloadDdlLogs

This API is used to obtain links for downloading DDL logs of a specified instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/ddl-log/download`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID of a tenant in a project.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters. Only letters, digits, and underscores (_) are allowed.
    
    **Default Value**
    
    N/A
  --log_ids.[N]
    required    array<string>    body    **Definition**
    
    List of DDL log file IDs.
    
    **Constraints**
    
    A maximum of 10 IDs are allowed.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. Run `hcloud GaussDB DownloadDdlLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB DownloadDdlLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "log_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB DownloadDdlLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  download_files.[N].id
    string    **Definition**
    
    Log file ID.
    
    **Range**
    
    N/A
  download_files.[N].file_name
    string    **Definition**
    
    Log file name.
    
    **Range**
    
    N/A
  download_files.[N].file_size
    integer    **Definition**
    
    Log file size, in bytes.
    
    **Range**
    
    N/A
  download_files.[N].download_url
    string    **Definition**
    
    Link for downloading the log file.
    
    **Range**
    
    N/A
  download_files.[N].expire_time
    integer    **Definition**
    
    Link expiration time, in yyyy-MM-dd HH:mm:ss format.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_url": "https://dbs-0-cn-southwest-244-*************-common.***.********.**********.huawei.com:443/**************_7e8dfe8f580043d4a424f65b51c0e1f0in07/20260325/OmaLog/20260325190036_OmaLog?AWSAccessKeyId=****************\u0026Expires=1774533318\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=*************",
  "expire_time": "2026-03-26 12:00:00",
  "file_name": "20260326090259_OmaLog",
  "file_size": 1024000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
