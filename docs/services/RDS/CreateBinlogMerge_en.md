# CreateBinlogMerge

Merge Binlog

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/packlog`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --end_time
    required    integer    body    **Description**：
    
    Query end time, in Unix timestamp format, in milliseconds.
    
    **Limitations**：
    
    End time must be later than start time.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --start_time
    required    integer    body    **Description**：
    
    Query start time, in Unix timestamp format, in milliseconds.
    
    **Limitations**：
    
    Start time must be earlier than end time.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Examples

1. Run `hcloud RDS CreateBinlogMerge --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateBinlogMerge --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": 1,
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateBinlogMerge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "a9a19e6c-4e3a-4c7e-9e1d-6f8b2c5d7e9f"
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
