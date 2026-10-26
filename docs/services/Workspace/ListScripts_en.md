# ListScripts

Queries scripts.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scripts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    Script ID.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Script name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --type
    optional    string    query    Script type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListScripts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScripts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  scripts.[N].id
    string    Script ID.
  scripts.[N].name
    string    Script name.
  scripts.[N].description
    string    Description.
  scripts.[N].type
    string    Script type: **POWERSHELL**, **BAT**, or **SHELL**.
  scripts.[N].version
    string    Script version.
  scripts.[N].create_time
    string    Creation time.
  scripts.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "scripts": [
    {
      "create_time": "2024-12-25T07:09:33.224Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "type": "string",
      "update_time": "2024-12-25T07:09:33.224Z",
      "version": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
