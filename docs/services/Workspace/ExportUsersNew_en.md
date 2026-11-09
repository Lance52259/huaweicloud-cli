# ExportUsersNew

Exports users in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/{{project_id}}/users/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --active_type
    optional    string    body    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  --description
    optional    string    body    Description. Results of fuzzy query can be exported.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --language
    optional    string    body    Language. The default language is English.
    - **zh_CN**: Chinese
    - **en_US**: English
  --user_name
    optional    string    body    Desktop username. The value contains 1 to 20 characters and cannot contain special characters or start with a digit. Fuzzy search is supported.
  --user_names.[N]
    optional    array<string>    body    Desktop username list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportUsersNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUsersNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "active_type": "admin_activate",
    "description": "string",
    "enterprise_project_id": "string",
    "language": "zh_CN",
    "user_name": "string",
    "user_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportUsersNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
