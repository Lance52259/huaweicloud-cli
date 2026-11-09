# CancelConnectionProcess

Kill process

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/instance/kill-process`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --process_ids.[N]
    required    array<string>    body    The list of ids for scanning and killing sessions
  --kill_all
    optional    boolean    body    Whether to scan and kill all sessions
  --node_id
    optional    string    body    Instance Node ID, unique identifier of the instance node
  --node_role
    optional    string    body    node role
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CancelConnectionProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CancelConnectionProcess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "kill_all": false,
    "node_id": "node-123",
    "node_role": "master",
    "process_ids": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CancelConnectionProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Kill process count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
