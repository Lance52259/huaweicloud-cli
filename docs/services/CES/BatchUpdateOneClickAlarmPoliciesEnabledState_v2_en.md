# BatchUpdateOneClickAlarmPoliciesEnabledState

This API is used to batch enable or disable alarm rules for one service with one-click monitoring enabled.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/alarms/{{alarm_id}}/policies/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --one_click_alarm_id
    required    string    path    **Definition**
    One-click monitoring ID for a service.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters and digits.
    **Default Value**
    N/A
  --alarm_policy_ids.[N]
    required    array<string>    body    **Definition**
    Alarm policy ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
  --enabled
    required    boolean    body    **Definition**
    Whether to enable the alarm policy.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**
    true
  --action_type
    optional    string    body    **Definition**
    This parameter is used to disable one-click monitoring rules in batches.
    **Constraints**
    N/A
    **Range**
    - **disable**: disables one-click monitoring rules in batches.
    **Default Value**
    N/A
  --retain_when_all_disabled
    optional    boolean    body    **Definition**
    Whether to retain rule information when all alarm rules of one-click monitoring are disabled.
    **Constraints**
    N/A
    **Range**
    - **true**: retains rule information.
    - **false**: removes rule information.
    **Default Value**
    false
```

## Examples

1. Run `hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_type": "value",
    "alarm_policy_ids": [
      {}
    ],
    "enabled": true,
    "retain_when_all_disabled": true
  },
  "path": {
    "alarm_id": "value",
    "one_click_alarm_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alarm_policy_ids.[N]
    array<string>    **Definition**
    Alarm policy ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_policy_ids": [
    "alxdxxxdsw12321321"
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
### Error response example (HTTP 404)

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
