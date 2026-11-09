# CreateUsers

This API is used to create a DDM account. DDM accounts can be used to connect to and manage schemas. Up to 100 DDM accounts can be created for a DDM instance, and one DDM account can be associated with multiple schemas.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --users.[N].base_authority.[N]
    required    array<string>    body    Basic permissions of the DDM account.
    
    The value can be CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, and SELECT.
  --users.[N].name
    required    string    body    Username of the DDM account, which: 
    
    - Can include 1 to 32 characters.
    - Must start with a letter.
    - Can contain only letters, digits, and underscores (_).
  --users.[N].password
    required    string    body    Password of the DDM account.
  --users.[N].databases.[N].name
    optional    string    body    Name of the associated schema.
  --users.[N].description
    optional    string    body    Description of the DDM account, which cannot exceed 256 characters. This parameter is left empty by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "base_authority": [
          {}
        ],
        "databases": [
          {
            "name": "DDMdb1"
          }
        ],
        "description": "",
        "name": "DDMuser1",
        "password": "Axejs@98a"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM CreateUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].name
    string    Username of the DDM account.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "name": "DDMuser1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
