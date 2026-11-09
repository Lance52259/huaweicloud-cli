# BatchUpdateJobRolePermission

This API is used to modifying task permissions in batches.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/job/permissions/batch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_ids.[N]
    optional    array<string>    body    A collection of task IDs.
  --permissions.[N].count
    optional    integer    body    Quantity.
  --permissions.[N].devuc_role_id
    optional    string    body    The role ID of devuc.
  --permissions.[N].id
    optional    integer    body    Primary key ID
  --permissions.[N].is_copy
    optional    boolean    body    Permission for cloning.
  --permissions.[N].is_delete
    optional    boolean    body    Permission for deletion.
  --permissions.[N].is_execute
    optional    boolean    body    Permissions for execution.
  --permissions.[N].is_forbidden
    optional    boolean    body    Permission for disabling.
  --permissions.[N].is_manager
    optional    boolean    body    Permission for management.
  --permissions.[N].is_modify
    optional    boolean    body    Permission for modification.
  --permissions.[N].is_view
    optional    boolean    body    Permissions for view.
  --permissions.[N].role_id
    optional    integer    body    Role ID.
  --permissions.[N].role_name
    optional    string    body    Role name.
  --project_id
    optional    string    body    CodeArts project ID. For details about how to obtain the CodeArts project ID, see [Obtaining a CodeArts Project ID](https://support.huaweicloud.com/api-codeci/cloudbuild_03_0022.html).
  --project_switch
    optional    boolean    body    Whether to synchronize the latest project permissions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "permissions": [
      {
        "count": 0,
        "devuc_role_id": "string",
        "id": 0,
        "is_copy": true,
        "is_delete": true,
        "is_execute": true,
        "is_forbidden": true,
        "is_manager": true,
        "is_modify": true,
        "is_view": true,
        "role_id": 0,
        "role_name": "string"
      }
    ],
    "project_id": "66936fb8ea74472dbe7b05a46a50e62c",
    "project_switch": false
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result
    string    Result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
