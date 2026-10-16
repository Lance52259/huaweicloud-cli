# RestartGraph2

This API is used to forcibly start a graph, especially for running graphs or those are being imported, exported, and cleared. If a graph is forcibly restarted, asynchronous tasks of the graph are failed state and the graph is stopped and started.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/restart`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
```

## Examples

```bash
hcloud GES RestartGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of a forcible restart job. This parameter is left blank when the request fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7016",
  "error_msg": "The request is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
