# BatchCreateSecurityPermissionSetMembers

Creating Permission Set Members in Batches

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --permission_set_id
    required    string    path    permission set id
  --auto_sync
    optional    boolean    body    Indicates whether to automatically trigger synchronization. The default value is false.
  --members.[N].member_id
    optional    string    body    member id
  --members.[N].member_name
    optional    string    body    member name
  --members.[N].member_type
    optional    string    body    member type, USER, USER_GROUP, WORKSPACE_ROLE
  --members.[N].workspace
    optional    string    body    workspace
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_sync": true,
    "members": [
      {
        "member_id": "string",
        "member_name": "string",
        "member_type": "USER",
        "workspace": "string"
      }
    ]
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
