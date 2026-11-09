# UpdateNode

This API is used to update node information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/{{node_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Node ID.
  --workspace_id
    required    string    path    Workspace ID.
  --custom_label
    optional    string    body    Custom tag.
  --data_center
    optional    string    body    Data center.
  --description
    optional    string    body    Description.
  --maintainer
    optional    string    body    Maintenance engineer.
  --network_plane
    optional    string    body    Network plane.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateNode/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateNode/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_label": "siteMonitor-m2h6",
    "data_center": "Option 1",
    "description": "Description.",
    "maintainer": "user name (00123456)",
    "network_plane": "Option 1"
  },
  "path": {
    "node_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Result status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
