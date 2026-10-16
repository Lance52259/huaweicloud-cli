# RegisterScenes2

This API is used to subscribe to a scene analysis plugin so that you can use the function through the service plane APIs.
> A subscribed plugin cannot be subscribed repeatedly. To update the plugin, cancel the subscription and subscribe to it again after update.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/scenes/register`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --scenes.[N].applications.[N]
    optional    array<string>    body    List of applications you want to subscribe to (not supported currently).
  --scenes.[N].name
    optional    string    body    Scene name
```

## Examples

1. Run `hcloud GES RegisterScenes2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES RegisterScenes2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "scenes": [
      {
        "applications": [
          {}
        ],
        "name": "value"
      }
    ]
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GES RegisterScenes2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Subscription result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8402",
  "error_msg": "graph [demo] is not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
