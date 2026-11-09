# ListConfigurationApplyHistories

Parameter Group Application History V3

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/apply-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
hcloud DDM ListConfigurationApplyHistories --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].applied_at
    string    **Parameter Explanation**：
    
    Application Date.
    
    **Parameter Range**：
    
    Not applicable.
  histories.[N].apply_result
    string    **Parameter Explanation**：
    
    Application results.
    
    **Parameter Range**：
    
    Not applicable.
  histories.[N].error_message
    string    **Parameter Explanation**：
    
    Error information for applying the parameter group to the instance. If the parameter group is applied successfully, an empty response is returned.
    
    **Parameter Range**：
    
    Not applicable.
  histories.[N].target_id
    string    **Parameter Explanation**：
    
    Parameter group ID.
    
    **Parameter Range**：
    
    Not applicable.
  histories.[N].target_name
    string    **Parameter Explanation**：
    
    The name of the parameter group.
    
    **Parameter Range**：
    
    Not applicable.
  total
    integer    **Parameter Explanation**：
    
    Pagination parameters: Number of records per page.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied_at": 1767682787000,
      "apply_result": "SUCCESS",
      "error_code": "",
      "target_id": "59974b82e7xxxxxxxxxx9802d28bbe18in09",
      "target_name": "ddm-wy"
    },
    {
      "applied_at": 1767682787000,
      "apply_result": "SUCCESS",
      "error_code": "",
      "target_id": "59974b82e7xxxxxxxxxx9802d28bbe18in09",
      "target_name": "ddm-wy"
    }
  ],
  "total": 9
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
