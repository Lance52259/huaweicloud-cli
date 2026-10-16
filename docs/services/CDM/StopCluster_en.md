# StopCluster

This API is used to stop a cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST 02 /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --stop.stopMode
    required    string    body    Stop mode
    - **IMMEDIATELY**: immediate stop
    - **GRACEFULLY**: graceful stop
  --stop.delayTime
    optional    integer    body    Stop delay, in seconds. This parameter is valid only when **stopMode** is set to **GRACEFULLY**. If the value of this parameter is set to **-1**, the system waits for all jobs to complete and stops accepting new jobs. If the value of this parameter is greater than **0**, the system stops the cluster after the specified time and stops accepting new jobs.
```

## Examples

```bash
hcloud CDM StopCluster --cli-profile=profileName --project_id=value --cluster_id=value --stop.stopMode=value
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
