# BatchEnableAlarmRules

This API is used to enable or disable alarm rules in batches.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/alarms/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_enabled
    required    boolean    body    **Definition**
    Whether to enable the alarm rule.
    **Constraints**
    N/A
    **Range**
    A boolean value.
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    **true**
  --alarm_ids.[N]
    required    array<string>    body    **Definition**
    Alarm rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **al** and is followed by 22 characters that may include letters, digits, or a combination of both.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchEnableAlarmRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchEnableAlarmRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_enabled": true,
    "alarm_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchEnableAlarmRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_ids.[N]
    array<string>    **Definition**
    Alarm rule ID. Example: **al123232232341232132**
    **Range**
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It contains 24 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_ids": [
    "alCzk8o9dtSQHtiDgb44Eepw"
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
