# RunDataAuthorizationAction

This API is used to grant database or table data usage permission to specified users. The user group containing the authorized user must have the Tenant Guest permission in the region to which the user group belongs.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/user-authorization`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Permission granting or revocation action. The value can be grant, revoke, or update. A user can perform the update operation only when the user has both the grant and revoke permissions.
  --privileges.[N].object
    required    string    body    Data objects to be assigned. If they are named. The naming format is 
    databases.Database name, data in the entire database will be shared. databases.Database name.tables.Table name, data in the specified table will be shared. databases.Database name.tables.Table name.columns.Column name, data in the specified column will be shared. jobs.flink.Flink job ID, data the specified job will be shared. groups.Package group name, data in the specified package group will be shared. resources.Package name, data in the specified package will be shared.
  --privileges.[N].privileges.[N]
    required    array<string>    body    List of permissions to be granted, revoked, or updated. If Action is Update and the update list is empty, all permissions of the user in the database or table are revoked.
  --user_name
    required    string    body    Name of the user who is assigned the required permissions. The user has the permission to access the specified database or data table, and the access permission is revoked or updated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI RunDataAuthorizationAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RunDataAuthorizationAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "grant",
    "privileges": [
      {
        "object": "databases.db1.tables.tb2.columns.column1",
        "privileges": [
          {}
        ]
      }
    ],
    "user_name": "user2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI RunDataAuthorizationAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "message"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
