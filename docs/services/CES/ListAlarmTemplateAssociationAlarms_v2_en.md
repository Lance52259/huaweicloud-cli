# ListAlarmTemplateAssociationAlarms

This API is used to query alarm rules associated with the alarm template.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarm-templates/{{template_id}}/association-alarms`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    **Definition**
    Alarm template ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and can contain letters and digits. It can contain 2 to 64 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100.
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 0 to 10,000.
    **Default Value**
    0
```

## Examples

```bash
hcloud CES ListAlarmTemplateAssociationAlarms/v2 --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarms.[N].alarm_id
    string    **Definition**
    Alarm template ID.
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It contains 24 characters.
  alarms.[N].name
    string    **Definition**
    Alarm rule name.
    **Range**
    The value allows 1 to 128 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
  alarms.[N].description
    string    **Definition**
    Alarm rule description.
    **Range**
    0 to 256 characters.
  count
    integer    **Definition**
    Total number of alarm rules.
    **Range**
    0 to 1,000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarms": [
    {
      "alarm_id": "al12345678901234567890",
      "description": "Alarm rule list.",
      "name": "test"
    }
  ],
  "count": 100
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
