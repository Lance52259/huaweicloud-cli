# ListPackLogInfos

list packlog infos.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/packlog/infos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    instance id。
    
    **Limitations**：
    
    None。
  --limit
    optional    integer    query    **Description**：
    
    limit default 10,from 1-100.
    
    **Limitations**：
    
    None.
  --offset
    optional    integer    query    **Description**：
    
    Index position.
    
    **Limitations**：
    
    None.
```

## Examples

1. Run `hcloud RDS ListPackLogInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPackLogInfos --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListPackLogInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pack_log_infos": [
    {
      "file_name": "ef561226aee54ba89a2ee752cd9de2fx_e67d9956f8d143ab85dcff32484b68d8in01_PackLog_815635c7-22ff-4d84-8be5-89602c8c154d_1715067022363_.tar.gz",
      "id": "815635c7-22ff-4d84-8be5-89602c8c154d",
      "instance_id": "e67d9956f8d143ab85dcff32484b68d8in01",
      "query_end_time": 1715235844000,
      "query_start_time": 1715234525000,
      "size": 982,
      "size_unit": "KB",
      "status": "Active"
    }
  ],
  "total_count": 100
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
