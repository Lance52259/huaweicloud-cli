# ExportUserGroupsNew

Exports a user group in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/{{project_id}}/groups/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_ids.[N]
    optional    array<string>    body    User group ID list. If this parameter is specified, the intersection of the filtering results is obtained.
  --language
    optional    string    body    Language, which is used for Excel title internationalization.
    * **zh_CN**: Chinese.
    * **en_US**: English.
  --name
    optional    string    body    Keyword for fuzzy search of user groups.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportUserGroupsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserGroupsNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_ids": [
      {}
    ],
    "language": "zh_CN",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportUserGroupsNew --cli-profile=profileName --cli-jsonInput=request.json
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
