# StartCluster

This API is used to start a cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST 01 /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --start
    required    object    body    Starting a cluster. This parameter is an empty object.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM StartCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM StartCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "start": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM StartCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobId.[N]
    array<string>    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": [
    "ff8080815e59d92d015e5b27ccb0004d"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
