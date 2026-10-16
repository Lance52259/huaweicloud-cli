# StartCluster

This API is used to start a cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST 01 /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --start
    required    object    body    Starting a cluster. This parameter is an empty object.
```

## Examples

1. Run `hcloud CDM StartCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM StartCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CDM StartCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
