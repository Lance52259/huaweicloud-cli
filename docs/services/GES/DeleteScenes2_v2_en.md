# DeleteScenes2

this is a demo

- Service: GES (GES)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/graphs/scenes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scene_name
    required    string    query    this is a demo
  --application_name
    optional    string    query    this is a demo
```

## Examples

```bash
hcloud GES DeleteScenes2/v2 --cli-profile=profileName --project_id=value --scene_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    delete scenes result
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
  "error_code": "GES.7016",
  "error_msg": "this is a demo"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
