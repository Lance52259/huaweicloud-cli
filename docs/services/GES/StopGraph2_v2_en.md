# StopGraph2

This API is used to close a graph. After the graph is created, you can disable it if it is not used temporarily.
> Instances of disabled graphs are not charged.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/stop`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
```

## Examples

```bash
hcloud GES StopGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the graph stopping job. Graph object. If the request fails, this parameter is left empty.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080816025a0a1016025a5a2700007"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7001",
  "error_msg": "The graph is not running."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
