# BatchUpdateNotificationMaskTime

Modify the masking time of alarm masking rules in batches.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notification-masks/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --mask_type
    required    string    body    **Definition**
    Masking type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **START_END_TIME**: Alarms are masked by start time and end time.
    - **FOREVER_TIME**: Alarms are masked permanently.
    - **CYCLE_TIME**: Alarms are masked by period.
    **Default Value**
    N/A
  --notification_mask_ids.[N]
    required    array<string>    body    **Definition**
    Masking rule ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **nm** and is followed by up to 62 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --effective_timezone
    optional    string    body    **Definition**
    Time zone, for example, **GMT-08:00**, **GMT+08:00**, or **GMT+0:00**.
    **Constraints**
    N/A
    **Range**
    1 to 16 characters
    **Default Value**
    N/A
  --end_date
    optional    string    body    **Definition**
    Masking end date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  --end_time
    optional    string    body    **Definition**
    Masking end time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
  --start_date
    optional    string    body    **Definition**
    Masking start date.
    **Constraints**
    N/A
    **Range**
    The value contains 10 characters and is in the yyyy-MM-dd format.
    **Default Value**
    N/A
  --start_time
    optional    string    body    **Definition**
    Masking start time.
    **Constraints**
    N/A
    **Range**
    The value contains eight characters in the HH:mm:ss format.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES BatchUpdateNotificationMaskTime/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES BatchUpdateNotificationMaskTime/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "effective_timezone": "GMT-08:00",
    "end_date": "yyyy-MM-dd",
    "end_time": "HH:mm:ss",
    "mask_type": "START_END_TIME",
    "notification_mask_ids": [
      {}
    ],
    "start_date": "yyyy-MM-dd",
    "start_time": "HH:mm:ss"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES BatchUpdateNotificationMaskTime/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
