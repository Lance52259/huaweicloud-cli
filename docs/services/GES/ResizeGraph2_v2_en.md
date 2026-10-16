# ResizeGraph2

This API is used to resize a graph instance.
> After the graph is resized, you need to re-create all indexes including composite indexes and full-text indexes.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --resize.graph_size_type_index
    required    string    body    Graph flavor. Currently, the value can be 2, 3, 4, or 5, indicating 10-million-edge, 100-million-edge, 1-billion-edge, or 10-billion-edge, respectively.
```

## Examples

```bash
hcloud GES ResizeGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value --resize.graph_size_type_index=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the ID of the resize job. This parameter is left blank when the request fails.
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
  "error_code": "GES.8012",
  "error_msg": "graph [demo] is not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
