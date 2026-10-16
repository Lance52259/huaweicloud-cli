# RebootCluster

The cluster will be unavailable during the restart process. Please proceed with caution. For clusters that are currently in operation, the restart process will automatically stop the Logstash process. If the "Keep Alive" setting for the pipeline list is set to "No," all running pipelines will be set to a stopped state. If the "Keep Alive" setting is set to "Yes," it will trigger the Logstash process recovery mechanism, setting the status of the pipelines to "Recovering." If the Logstash process is restarted within ten minutes, the pipeline status will return to "Working"; otherwise, it will be set to "Failed.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/reboot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the ID of the cluster to be operated on.
```

## Examples

```bash
hcloud CSS RebootCluster/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
