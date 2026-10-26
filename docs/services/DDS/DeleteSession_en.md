# DeleteSession

This API is used to kill sessions of an instance node.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/nodes/{{node_id}}/session`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Specifies the node ID. The following nodes can be queried: mongos nodes in the cluster, and all nodes in the replica set and single node instances.
  --sessions.[N]
    required    array<string>    body    Specifies the IDs of sessions to be terminated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS DeleteSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS DeleteSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sessions": [
      {}
    ]
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS DeleteSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
