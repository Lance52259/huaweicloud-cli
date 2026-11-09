# ListDdmUsers

Query Account List

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    **Parameter Explanation**：
    
    Pagination parameter: number of records per page.
    
    **Parameter Range**：
    
    Greater than 0 and less than or equal to 128.
  offset
    integer    **Parameter Explanation**：
    
    Pagination parameter: start value.
    
    **Parameter Range**：
    
     Greater than or equal to 0.
  total
    integer    **Parameter Explanation**：
    
    Total number of records.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].base_authority.[N]
    array<string>    **Parameter Explanation**：
    
    DDM instance account base permissions.
    
    **Parameter Range**：
    
    Values can be: CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, SELECT.
  users.[N].created
    string    **Parameter Explanation**：
    
    DDM instance account creation time.
    
    The format is yyyy-mm-ddThh:mm:ssZ. Here, T indicates the start of a certain time; Z represents the time zone offset, for example, Beijing time is displayed with an offset of +0800.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].databases.[N].name
    string    **Parameter Explanation**：
    
    Associated logical database name.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].description
    string    **Parameter Explanation**：
    
    Account description information.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].expiration_time
    string    **Parameter Explanation**：
    
    DDM instance account creation time.
    
    The format is yyyy-mm-ddThh:mm:ssZ. Here, T indicates the start of a certain time; Z represents the time zone offset, for example, Beijing time is displayed with an offset of +0800.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].name
    string    **Parameter Explanation**：
    
    DDM instance account name.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].password_last_changed
    string    **Parameter Explanation**：
    
    DDM instance account password last modification time.
    
    The format is yyyy-mm-ddThh:mm:ssZ. Here, T indicates the start of a certain time; Z represents the time zone offset, for example, Beijing time is displayed with an offset of +0800.
    
    **Parameter Range**：
    
    Not applicable.
  users.[N].password_lifetime
    integer    **Parameter Explanation**：
    
    DDM instance account password validity period.
    
    **Parameter Range**：
    
    Integer value range is 0-65535, unit is days.
    
    0 and empty indicate that the password never expires.
  users.[N].status
    string    **Parameter Explanation**：
    
    DDM instance account status.
    
    **Parameter Range**：
    
    Not applicable.
```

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
