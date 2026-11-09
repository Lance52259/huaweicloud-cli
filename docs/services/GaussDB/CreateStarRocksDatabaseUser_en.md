# CreateStarRocksDatabaseUser

This API is used to create a database account for a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --databases.[N]
    required    array<string>    body    Database list.
  --password
    required    string    body    Account password. The password must:
    - Consist of 8 to 32 characters.
    - Be different from the username or the username spelled backwards.
    - Contain at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters ~!@#%^*-_=+?,
  --user_name
    required    string    body    Username of the database account.
    The username can be 2 to 32 characters long. It must start with a lowercase letter and end with a lowercase letter or digit. Only lowercase letters, digits, and underscores (_) are allowed.
  --ddl
    optional    integer    body    Whether DDL permissions are granted. The default value is **0**.
    Value:
    - **0**: DDL permissions are not granted.
    - **1**: DDL permissions are granted.
  --dml
    optional    integer    body    DML permissions. The default value is **2**.
    Value:
    - **0**: read/write permission
    - **1**: read-only permission
    - **2**: read-only and configuration permissions
    - **3**: read/write and configuration permissions
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateStarRocksDatabaseUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateStarRocksDatabaseUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "databases": [
      {}
    ],
    "ddl": 0,
    "dml": 2,
    "password": "Rds_1234",
    "user_name": "user_test"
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
hcloud GaussDB CreateStarRocksDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Request result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
