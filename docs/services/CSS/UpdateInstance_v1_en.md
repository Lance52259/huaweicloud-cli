# UpdateInstance

This API is used to replace a failed node.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/instance/{{instance_id}}/replace`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where nodes are to be replaced
  --instance_id
    required    string    path    ID of the node to be replaced
  --agency
    optional    string    query    Delegate Name, delegate to CSS service, allowing CSS to invoke your other cloud services.
  --migrateData
    optional    string    query    Whether to migrate data.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateInstance/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "agency": "value",
    "migrateData": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpdateInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
