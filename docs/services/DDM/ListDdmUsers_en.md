# ListDdmUsers

Query Account List

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --limit
    optional    integer    query    **Parameter Explanation**:
    
    Pagination parameter: number of records per page.
    
    **Constraints**:
    
    Not applicable.
    
    **Value Range**:
    
    Greater than 0 and less than or equal to 128.
    
    **Default Value**:
    
    Default value is 10.
  --offset
    optional    integer    query    **Parameter Explanation**:
    
    Pagination parameter: starting value.
    
    **Constraints**:
    
    Not applicable.
    
    **Value Range**:
    
    Greater than or equal to 0.
    
    **Default Value**:
    
    Default value is 0.
```

## Examples

```bash
hcloud DDM ListDdmUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 1,
  "offset": 0,
  "total": 3,
  "users": [
    {
      "base_authority": [
        "SELECT"
      ],
      "created": "2025-12-12T04:03:46+0000",
      "databases": [
        {
          "name": "logicdb1"
        }
      ],
      "description": "for project a",
      "name": "testuser",
      "password_last_changed": "2025-12-12T04:03:46+0000",
      "password_lifetime": null,
      "status": "RUNNING"
    }
  ]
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
