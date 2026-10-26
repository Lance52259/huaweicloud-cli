# UpdateHotkeyAutoScanConfig

This API is used to configure automatic hot key analysis.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/hotkey/autoscan`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enable_auto_scan
    optional    boolean    body    Whether to enable scheduled cache analysis.
  --schedule_at.[N]
    optional    array<string>    body    UTC time of the day that cache analysis is scheduled for. Example: **21:00**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS UpdateHotkeyAutoScanConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateHotkeyAutoScanConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable_auto_scan": true,
    "schedule_at": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS UpdateHotkeyAutoScanConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  enable_auto_scan
    boolean    Whether to enable scheduled cache analysis.
  schedule_at.[N]
    array<string>    UTC time of the day that analysis is scheduled for. Example: **21:00**.
  updated_at
    string    Time when the configuration is updated. The time format is 2020-06-15T02:21:18.669Z.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable_auto_scan": true,
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "schedule_at": [
    "21:00"
  ],
  "updated_at": "2020-06-17T02:42:40.793Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4922",
  "error_msg": "Does not support hotkey analyze."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
