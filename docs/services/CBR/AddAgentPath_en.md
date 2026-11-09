# AddAgentPath

This API is used to add the file paths you want to back up from a client. Path validity will not be checked.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/agents/{{agent_id}}/add-path`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    path    Client ID
  --add_path.[N]
    required    array<string>    body    Details of the paths to be added
  --exclude_path.[N].exclude_path_name.[N]
    optional    array<string>    body    Excluded directory list
  --exclude_path.[N].path_name
    optional    string    body    Backup directory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR AddAgentPath --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR AddAgentPath --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_path": [
      {}
    ],
    "exclude_path": [
      {
        "exclude_path_name": [
          {}
        ],
        "path_name": "string"
      }
    ]
  },
  "path": {
    "agent_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR AddAgentPath --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  added.[N]
    array<string>    List of the added paths
  existed.[N]
    array<string>    List of the existing paths
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added": [
    "/opt/backup",
    "/var/log"
  ],
  "existed": [
    "/tmp/backup"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
