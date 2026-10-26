# CompareConfiguration

Comparing Parameter Templates

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/difference`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --source_id
    required    string    body    **Description**：
    
    Source parameter template ID.
    
    **Limitations**：
    
    None.
  --target_id
    required    string    body    **Description**：
    
    Target parameter template ID.
    
    **Limitations**：
    
    None.
```

## Examples

```bash
hcloud RDS CompareConfiguration --cli-profile=profileName --project_id=value --source_id=value --target_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "parameters": [
    {
      "name": "parameter1",
      "source_value": "OFF",
      "target_value": "ON"
    },
    {
      "name": "parameter2",
      "source_value": "300",
      "target_value": "127"
    }
  ],
  "source_id": "3bc1e9cc0d34404b9225ed7a58fb284epr01",
  "source_name": "parameter-group-1",
  "target_id": "6f906cd03be84aff81cd41c4c61434e0pr01",
  "target_name": "parameter-group-2"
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
