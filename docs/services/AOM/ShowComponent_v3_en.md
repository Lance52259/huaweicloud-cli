# ShowComponent

This API is used to query the details of a component.

- Service: AOM (AOM)
- API Version: v3
- Request: `GET /v1/components/{{component_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --component_id
    required    string    path    Component ID.
```

## Examples

```bash
hcloud AOM ShowComponent/v3 --cli-profile=profileName --component_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  aom_id
    string    aomId
  app_id
    string    Application ID.
  create_time
    string    Creation time.
  creator
    string    Creator.
  description
    string    Description.
  id
    string    Component ID.
  modified_time
    string    Modification time.
  modifier
    string    User who makes the modification.
  name
    string    Component name.
  register_type
    string    Registration method.
  sub_app_id
    string    Sub-application ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aom_id": null,
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "create_time": "2023-02-03 10:47:38",
  "creator": "xxx",
  "description": null,
  "id": "28c600be47374b9697404b0f58263d1c",
  "modified_time": "2023-02-03 10:47:38",
  "modifier": "xxx",
  "name": "component1",
  "register_type": "API",
  "sub_app_id": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
