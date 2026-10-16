# CompareParameterGroups

Compare Parameter Groups V3

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/configurations/diff`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_id
    required    string    body    **Parameter Explanation**：
    
    Source parameter group ID.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, and its length is 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --target_id
    required    string    body    **Parameter Explanation**：
    
    Target parameter group ID.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, and its length is 36 characters.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

```bash
hcloud DDM CompareParameterGroups --cli-profile=profileName --project_id=value --source_id=value --target_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "parameters": [
    {
      "name": "ddl_flowcontrol_threshold",
      "source_value": "1005",
      "target_value": "10000"
    }
  ],
  "source_id": "849c450a43xxxxxxxxxxf33cff5f0717pr09",
  "source_name": "paramTemplate-test",
  "target_id": "8368f6642dxxxxxxxxxx9d683c00b7f0pr09",
  "target_name": "paramTemplate-2b7f"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
