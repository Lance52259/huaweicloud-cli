# ShowComponentByName

This API is used to query the details of a component based on the component name.

- Service: AOM (AOM)
- API Version: v3
- Request: `GET /v1/components/application/{{application_id}}/name/{{component_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID.
  --component_name
    required    string    path    Component name.
```

## Examples

```bash
hcloud AOM ShowComponentByName/v3 --cli-profile=profileName --application_id=value --component_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Component name.
  id
    string    Component ID.
  aom_id
    string    aomId
  app_id
    string    Application ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aom_id": null,
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "id": "28c600be47374b9697404b0f58263d1c",
  "name": "component1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
