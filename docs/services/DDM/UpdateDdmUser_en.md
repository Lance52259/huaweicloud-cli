# UpdateDdmUser

Modify the permissions or the association with logical databases for an existing DDM account.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/users/{{username}}`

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
  --username
    required    string    path    **Parameter Explanation**：
    
    Name of the account to be modified.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --base_authority.[N]
    optional    array<string>    body    **Parameter Explanation**：
    
    Base permissions of DDM instance account.
    
    **Constraints**：
    
    none.
    
    **Value Range**：
    
    Any combination of CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, SELECT.
    
    **Default Value**：
    
    Not applicable.
  --databases.[N].name
    optional    string    body    **Parameter Explanation**：
    
    Name of the already created logical database. Indicates granting logical database permissions to the account.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --description
    optional    string    body    **Parameter Explanation**：
    
    Description of the instance account.
    
    **Constraints**：
    
    - Length does not exceed 256 characters.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
  --password_lifetime
    optional    integer    body    **Parameter Explanation**：
    
    Password lifetime of the DDM instance account.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Value range is an integer from 0 to 65535, in days.
    
    0 and empty indicate that the password never expires.
    
    **Default Value**：
    
    Default value is empty, indicating the password never expires.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM UpdateDdmUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UpdateDdmUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "base_authority": [
      {}
    ],
    "databases": [
      {
        "name": "logicdbname"
      }
    ],
    "description": "user for project a",
    "password_lifetime": "365"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM UpdateDdmUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
