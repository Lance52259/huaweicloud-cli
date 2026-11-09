# ModifySecurityAdmin

This API is used to create or update a security administrator.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/admin`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --manager_id
    optional    string    body    Administrator ID. If the administrator type is user, set this parameter to the IAM user ID. If the administrator type is user group, set this parameter to the IAM user group ID.
  --manager_name
    optional    string    body    Administrator name. If the administrator type is user, set this parameter to the IAM username. If the administrator type is user group, set this parameter to the IAM user group name.
  --manager_type
    optional    string    body    Administrator type. The value can be **USER** or **USER_GROUP**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ModifySecurityAdmin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ModifySecurityAdmin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "manager_id": "string",
    "manager_name": "string",
    "manager_type": "USER"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ModifySecurityAdmin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  manager_type
    string    Administrator type. The value can be **USER** or **USER_GROUP**.
  manager_id
    string    Administrator ID. If the administrator type is user, set this parameter to the IAM user ID. If the administrator type is user group, set this parameter to the IAM user group ID.
  manager_name
    string    Administrator name. If the administrator type is user, set this parameter to the IAM username. If the administrator type is user group, set this parameter to the IAM user group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "manager_id": "0833a5737480d53b2f25c010dc1a7b88",
  "manager_name": "test_user",
  "manager_type": "USER"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
