# ListPipelines

This API is used to query the pipeline list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listpipelines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    string    query    Number of displayed items on each page, the default value is 10.
  --offset
    optional    string    query    The start value of the query, default value is 0.
```

## Examples

```bash
hcloud CSS ListPipelines/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pipelines.[N].name
    string    Configuration file name.
  pipelines.[N].status
    string    Pipeline status.
  pipelines.[N].keepAlive
    boolean    Whether to enable the keepalive function.
  pipelines.[N].events
    string    Only the events in the running state can be viewed in real time after a manual refresh. For events in the Stopped state, you can check the amount of migrated data at the output terminal.
  pipelines.[N].updateAt
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipelines": [
    {
      "events": "xxxxxxxx",
      "keepAlive": false,
      "name": "conf1",
      "status": "stopped",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
