# ResetParameterGroup

Update Parameter Group V3

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Parameter Explanation**:
    
    Parameter group ID.
    
    **Constraints**:
    
    Not applicable.
    
    **Value Range**:
    
    Can only consist of English letters and numbers, and the length is 36 characters.
    
    **Default Value**:
    
    Not applicable.
  --values.{*}
    required    string    body    **Parameter Explanation**：
    
    The modified value.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Characters with a length ranging from 1 to 64, consisting of a-z, A-Z, 0-9, ., _, and -.
    
    **Default Value**：
    
    Not applicable.
  --description
    optional    string    body    **Parameter Explanation**：
    
    Description.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Characters that are not 0-256 in range! , <, >, =, &, " or '.
    
    **Default Value**：
    
    Not applicable.
  --name
    optional    string    body    **Parameter Explanation**：
    
    The name of the parameter.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Characters with a length ranging from 1 to 64, consisting of a-z, A-Z, 0-9, ., _, and -.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

1. Run `hcloud DDM ResetParameterGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ResetParameterGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ResetParameterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "need_restart": false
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
