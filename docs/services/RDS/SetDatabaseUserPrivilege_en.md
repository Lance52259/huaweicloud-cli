# SetDatabaseUserPrivilege

Set the database user permission to read-only or read-write.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/user-privilege`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    language
  --instance_id
    required    string    path    instance ID
  --all_users
    required    boolean    body    Indicates whether to set all users.
  --readonly
    required    boolean    body    Indicates whether the permission is read-only.
  --user_name
    optional    string    body    Database user name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetDatabaseUserPrivilege --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetDatabaseUserPrivilege --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "all_users": true,
    "readonly": true,
    "user_name": "value"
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
hcloud RDS SetDatabaseUserPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
