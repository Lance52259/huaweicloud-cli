# ShowEvent

This API is used to query event definitions.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/events/{{event_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_id
    required    string    path    Event ID.
```

## Examples

```bash
hcloud CloudDC ShowEvent --cli-profile=profileName --project_id=value --event_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Event code.
  status
    string    Status.
  name_cn
    string    Event name (in Chinese).
  name_en
    string    Event name (in English).
  effect_cn
    string    Event impact (in Chinese).
  effect_en
    string    Event impact (in English).
  suggestion_cn
    string    Event handling suggestion (in Chinese).
  suggestion_en
    string    Event handling suggestion (in English).
  reason_cn
    string    Event cause (in Chinese).
  reason_en
    string    Event cause (in English).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "",
  "effect_cn": "",
  "effect_en": "",
  "name_cn": "",
  "name_en": "",
  "reason_cn": "",
  "reason_en": "",
  "status": "",
  "suggestion_cn": "",
  "suggestion_en": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
