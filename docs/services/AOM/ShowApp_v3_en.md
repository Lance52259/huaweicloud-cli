# ShowApp

This API is used to obtain the details of an application.

- Service: AOM (AOM)
- API Version: v3
- Request: `GET /v1/applications/{{application_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud AOM ShowApp/v3 --cli-profile=profileName --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  aom_id
    string    AOM ID. If you leave this parameter empty, it will not be displayed.
  app_id
    string    Application ID.
  create_time
    string    Creation time.
  creator
    string    Creator.
  description
    string    Description.
  display_name
    string    Application name.
  eps_id
    string    Enterprise project ID.
  modified_time
    string    Modification time.
  modifier
    string    User who makes the modification.
  name
    string    Unique identifier.
  register_type
    string    Registration method.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "9616a75c75af4bcdacf38d77ff72a88e",
  "create_time": "2023-02-03 10:35:00",
  "creator": "xxx",
  "display_name": "exampleSW",
  "eps_id": "0",
  "modified_time": "2023-02-03 10:35:00",
  "modifier": "xxx",
  "name": "exampleSW",
  "register_type": "API"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
