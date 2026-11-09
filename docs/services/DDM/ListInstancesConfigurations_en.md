# ListInstancesConfigurations

Query Applicable Instance List V3

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/query-instances`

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
hcloud DDM ListInstancesConfigurations --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].instance_id
    string    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Parameter Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
  entities.[N].instance_name
    string    **Parameter Explanation**：
    
    Instance name.
    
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
  "entities": [
    {
      "instance_id": "34694c59f8xxxxxxxxxx35bd53e06d8bin09",
      "instance_name": "ddm-test"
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
