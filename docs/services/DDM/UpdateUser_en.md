# UpdateUser

This API is used to modify permissions and associated schemas of a DDM account.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/{{instance_id}}/users/{{username}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --username
    required    string    path    Username of the DDM account that you want to modify
  --user.base_authority.[N]
    optional    array<string>    body    Basic permissions of the DDM account. The default value is the original account permission.
    
    The value can be CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, and SELECT.
  --user.databases.[N].name
    optional    string    body    Schema name, which is case-insensitive. The databases and name fields must be both or neither specified.
    
    This parameter is left blank by default.
  --user.description
    optional    string    body    Description of the DDM account, which cannot exceed 256 characters.
    
    This parameter is left blank by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM UpdateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM UpdateUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "base_authority": [
        {}
      ],
      "databases": [
        {
          "name": "db_7350"
        }
      ],
      "description": "test11"
    }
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
hcloud DDM UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Username of the DDM account.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "ddmtest"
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
