# BatchDeleteOneClickAlarms

This API is used to batch disable one-click monitoring.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/one-click-alarms/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --one_click_alarm_ids.[N]
    required    array<string>    body    **Definition**
    One-click monitoring rule ID.
    **Constraints**
    N/A
    **Range**
    The value allows only letters and digits and can contain 1 to 64 characters.
    **Default Value**
    N/A
  --action_type
    optional    string    body    **Definition**
    Operation type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **disable**: disables one-click monitoring.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CES BatchDeleteOneClickAlarms/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchDeleteOneClickAlarms/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_type": "value",
    "one_click_alarm_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchDeleteOneClickAlarms/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  one_click_alarm_ids.[N]
    array<string>    **Definition**
    One-click monitoring rule ID.
    **Range**
    The value allows only letters and digits and can contain 1 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "one_click_alarm_ids": [
    "o1619578505263QkW3b66yo"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
