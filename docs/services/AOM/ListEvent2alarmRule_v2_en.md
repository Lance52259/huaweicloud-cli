# ListEvent2alarmRule

This API is used to query the event alarm rule list.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/event2alarm-rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AOM ListEvent2alarmRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].user_id
    string    Project ID.
  [N].name
    string    Rule name. 
    Enter a maximum of 100 characters and do not start or end with a special character. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  [N].description
    string    Rule description. 
    Enter a maximum of 1024 characters and do not start or end with an underscore (\_) or hyphen (-). Only letters, digits, and special characters (\_-<>=,.) are allowed.
  [N].create_time
    integer    Creation time.
  [N].update_time
    integer    Update time.
  [N].resource_provider
    string    Event source.
  [N].metadata.customField.[N]
    array<string>    Custom tag.
  [N].enable
    boolean    Whether to enable the rule.
  [N].trigger_policies.[N].id
    integer    ID.
  [N].trigger_policies.[N].name
    string    Event name.
  [N].trigger_policies.[N].trigger_type
    string    Trigger type. accumulative: Accumulated trigger. immediately: Immediate trigger.
  [N].trigger_policies.[N].period
    integer    Trigger cycle.
  [N].trigger_policies.[N].operator
    string    Comparison operator.
  [N].trigger_policies.[N].count
    integer    Number of trigger times.
  [N].trigger_policies.[N].level
    string    Alarm severity.
  [N].alarm_type
    string    Alarm type. notification: direct alarm reporting. denoising: alarm noise reduction.
  [N].action_rule
    string    Alarm action rule.
  [N].inhibit_rule
    string    Alarm suppression rule.
  [N].route_group_rule
    string    Alarm grouping rule.
  [N].event_names.[N]
    array<string>    Event name.
  [N].migrated
    boolean    Whether to migrate to AOM 2.0.
  [N].topics.[N].display_name
    string    Topic display name, which will be the name of an email sender. Max.: 192 bytes. This parameter is left blank by default.
  [N].topics.[N].name
    string    Name of the topic. Enter 1 to 255 characters starting with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  [N].topics.[N].push_policy
    integer    SMN message push policy. Options: 0 and 1.
  [N].topics.[N].status
    integer    Status of the topic subscriber. 0: The topic has been deleted or the subscription list of this topic is empty. 1: The subscription object is in the subscribed state. 2: The subscription object is in the unsubscribed or canceled state.
  [N].topics.[N].topic_urn
    string    Unique resource identifier of the topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "action_rule": "1",
    "alarm_type": "notification",
    "create_time": 1701442632968,
    "description": "",
    "enable": true,
    "event_names": [],
    "inhibit_rule": "",
    "metadata": {
      "customField": [
        "xxx"
      ]
    },
    "migrated": false,
    "name": "1jB5h6GnbY",
    "resource_provider": "AOM",
    "route_group_rule": "",
    "topics": [],
    "trigger_policies": [
      {
        "count": 99,
        "id": 0,
        "level": "",
        "name": "",
        "operator": "\u003e=",
        "period": 300,
        "trigger_type": "accumulative"
      }
    ],
    "update_time": 0,
    "user_id": "2a473356cca5487f8373be891bffc1cf"
  }
]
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
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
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
