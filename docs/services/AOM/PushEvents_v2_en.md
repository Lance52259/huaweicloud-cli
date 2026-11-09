# PushEvents

This API is used to report events and alarms to AOM. It is also used to clear alarms.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/push/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise-project-id
    optional    string    header    ID of the enterprise project to which the alarm belongs. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    If this parameter is not transferred, the default enterprise project will be used (ID: **0**).
  --action
    optional    string    query    Requested action.
    - If this parameter is not transferred or other values are transferred, an alarm or event is to be reported. By default, this parameter is left blank, indicating that an alarm or event is to be reported.
    - clear: An alarm is to be cleared.
  --events.[N].metadata.{*}
    required    string    body    Details about an event or alarm to be reported. The value is a key-value pair. Mandatory fields:
    - event_name: event or alarm name, which is a string.
    - event_severity: event or alarm severity, which is a string. Options:
       - Critical
       - Major
       - Minor
       - Info
    - event_type: event or alarm type, which is a string. Options:
      - event
      - alarm
    - resource_provider: name of a cloud service corresponding to an event, which is a string.
    
    - resource_type: type of the resource corresponding to an event, which is a string.
    
    - resource_id: resource ID corresponding to an event, which is a string.
    Length: 1 to 2,048 characters.
  --events.[N].annotations.{*}
    optional    object    body    Additional field for an event or alarm, which can be left blank.
  --events.[N].attach_rule.{*}
    optional    object    body    Reserved field for an event or alarm, which can be left blank.
  --events.[N].ends_at
    optional    integer    body    Time when an event or alarm is cleared (UTC timestamp precise down to the millisecond). 0 (default): The alarm is not cleared.
    
    Example: 2024-10-16 16:03:01 needs to be converted to UTC timestamp 1702759381000 using a tool.
    
    This parameter needs to be specified if the value of **action** is set to **clear**.
  --events.[N].id
    optional    string    body    Event or alarm ID, which is automatically generated when an event or alarm is generated.
    
    This parameter needs to be specified if the value of **action** is set to **clear**.
  --events.[N].starts_at
    optional    integer    body    Time when an event or alarm is generated (UTC timestamp precise down to the millisecond).
    
    Example: 2024-10-16 16:03:01 needs to be converted to UTC timestamp 1702759381000 using a tool.
    
    This parameter needs to be specified if the value of **action** is left blank (which indicates that an event or alarm is to be reported).
  --events.[N].timeout
    optional    integer    body    After how long will an alarm be automatically cleared. Max.: 15 days. Unit: ms. For example, if an alarm is cleared after 1 minute, set this parameter to **60000** If an alarm is cleared after 5 days, set this parameter to 7,200 × 60,000 (5 days × 24 hours × 60 minutes × 60,000 ms). By default, an alarm is cleared after 15 days. This parameter is not required when **action** is set to **clear**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM PushEvents/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM PushEvents/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "events": [
      {
        "annotations": {
          "{*}": "value"
        },
        "attach_rule": {
          "{*}": "value"
        },
        "ends_at": 0,
        "id": "string",
        "metadata": {
          "{*}": "value"
        },
        "starts_at": 0,
        "timeout": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM PushEvents/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.0400",
  "error_msg": "parse eventParam failed",
  "error_type": "SC_BAD_REQUEST"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
