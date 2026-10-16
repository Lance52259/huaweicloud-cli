# UpdateStarRockLtsConfig

This API is used to create LTS configurations in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/starrocks/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --log_configs.[N].instance_id
    required    string    body    **Definition**
    
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --log_configs.[N].log_type
    required    string    body    **Definition**
    Log type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --log_configs.[N].lts_group_id
    required    string    body    **Definition**
    LTS log group ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --log_configs.[N].lts_stream_id
    required    string    body    **Definition**
    LTS log stream ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud GaussDB UpdateStarRockLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateStarRockLtsConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "log_configs": [
      {
        "instance_id": "value",
        "log_type": "value",
        "lts_group_id": "value",
        "lts_stream_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateStarRockLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
