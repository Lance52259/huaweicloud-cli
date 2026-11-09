# AddEvent2alarmRule

This API is used to add an event alarm rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/event2alarm-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action_rule
    required    string    body    Alarm action rule.
  --alarm_type
    required    string    body    Alarm type. notification: direct alarm reporting. denoising: alarm noise reduction.
  --create_time
    required    integer    body    Creation time.
  --enable
    required    boolean    body    Whether to enable the rule.
  --name
    required    string    body    Rule name. 
    Enter a maximum of 100 characters and do not start or end with a special character. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --user_id
    required    string    body    Project ID.
  --description
    optional    string    body    Rule description. 
    Enter a maximum of 1024 characters and do not start or end with an underscore (\_) or hyphen (-). Only letters, digits, and special characters (\_-<>=,.) are allowed.
  --event_names.[N]
    optional    array<string>    body    Event name.
  --inhibit_rule
    optional    string    body    Alarm suppression rule.
  --metadata.customField.[N]
    optional    array<string>    body    Custom tag.
  --migrated
    optional    boolean    body    Whether to migrate to AOM 2.0.
  --resource_provider
    optional    string    body    Event source.
  --route_group_rule
    optional    string    body    Alarm grouping rule.
  --topics.[N].display_name
    optional    string    body    Topic display name, which will be the name of an email sender. Max.: 192 bytes. This parameter is left blank by default.
  --topics.[N].name
    optional    string    body    Name of the topic. Enter 1 to 255 characters starting with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --topics.[N].push_policy
    optional    integer    body    SMN message push policy. Options: 0 and 1.
  --topics.[N].status
    optional    integer    body    Status of the topic subscriber. 0: The topic has been deleted or the subscription list of this topic is empty. 1: The subscription object is in the subscribed state. 2: The subscription object is in the unsubscribed or canceled state.
  --topics.[N].topic_urn
    optional    string    body    Unique resource identifier of the topic.
  --trigger_policies.[N].count
    optional    integer    body    Number of trigger times.
  --trigger_policies.[N].id
    optional    integer    body    ID.
  --trigger_policies.[N].level
    optional    string    body    Alarm severity.
  --trigger_policies.[N].name
    optional    string    body    Event name.
  --trigger_policies.[N].operator
    optional    string    body    Comparison operator.
  --trigger_policies.[N].period
    optional    integer    body    Trigger cycle.
  --trigger_policies.[N].trigger_type
    optional    string    body    Trigger type. accumulative: Accumulated trigger. immediately: Immediate trigger.
  --update_time
    optional    integer    body    Update time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM AddEvent2alarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM AddEvent2alarmRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_rule": 11111,
    "alarm_type": "notification",
    "create_time": 1667315736507,
    "description": "",
    "enable": true,
    "event_names": [
      {}
    ],
    "inhibit_rule": "",
    "metadata": {
      "customField": [
        {}
      ]
    },
    "migrated": true,
    "name": "scl_test_event1",
    "resource_provider": "AOM",
    "route_group_rule": "",
    "topics": [
      {
        "display_name": "string",
        "name": "string",
        "push_policy": 0,
        "status": 0,
        "topic_urn": "string"
      }
    ],
    "trigger_policies": [
      {
        "count": 99,
        "id": 0,
        "level": "",
        "name": "",
        "operator": "\u003e=",
        "period": 300,
        "trigger_type": "accumulative: Accumulated trigger. immediately: Immediate trigger."
      }
    ],
    "update_time": 0,
    "user_id": "2a473356cca5487f8373be891bffc1cf"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM AddEvent2alarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
" "
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02011400",
  "error_msg": "actionRule is invalid!",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": "8fb508e9e31b44279016f708e1c60e4c"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
