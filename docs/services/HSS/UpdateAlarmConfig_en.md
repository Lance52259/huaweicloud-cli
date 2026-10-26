# UpdateAlarmConfig

This API is used to configure alarms.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/setting/alarm-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --alarm_level
    optional    string    body    Severity
  --alarm_type
    optional    string    body    Alarm type.
  --daily_alarm
    optional    boolean    body    Whether to enable daily alarms
  --display_name
    optional    string    body    Display Name
  --ignored_event_class_list.[N]
    optional    array<string>    body    Ignored event list
  --realtime_alarm
    optional    boolean    body    Whether to enable the real-time alarm function
  --topic_urn
    optional    string    body    Send SMS
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdateAlarmConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateAlarmConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_level": "value",
    "alarm_type": "value",
    "daily_alarm": true,
    "display_name": "value",
    "ignored_event_class_list": [
      {}
    ],
    "realtime_alarm": true,
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdateAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
