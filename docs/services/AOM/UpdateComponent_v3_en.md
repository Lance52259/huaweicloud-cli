# UpdateComponent

This API is used to modify a component.

- Service: AOM (AOM)
- API Version: v3
- Request: `PUT /v1/components/{{component_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --component_id
    required    string    path    Component ID.
  --name
    required    string    body    Component name.
  --description
    optional    string    body    Component description.
```

## Examples

```bash
hcloud AOM UpdateComponent/v3 --cli-profile=profileName --component_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
