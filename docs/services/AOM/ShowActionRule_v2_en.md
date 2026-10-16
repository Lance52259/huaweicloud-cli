# ShowActionRule

This API is used to query an alarm action rule based on the rule name.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alert/action-rules/{{rule_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_name
    required    string    path    Alarm rule name.
```

## Examples

```bash
hcloud AOM ShowActionRule/v2 --cli-profile=profileName --project_id=value --rule_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_name
    string    Rule name. 
    Enter a maximum of 100 characters and do not start or end with a special character. Only letters, digits, and underscores (_) are allowed.
  project_id
    string    Project ID.
  user_name
    string    Member account name.
  desc
    string    Rule description. 
    Enter a maximum of 1024 characters and do not start or end with an underscore (\_). Only digits, letters, underscores (\_), asterisk (*), and spaces are allowed.
  type
    string    Action type. Default: Notification.
  notification_template
    string    Message template.
  create_time
    integer    Creation time.
  update_time
    integer    Modification time
  time_zone
    string    Time zone.
  smn_topics.[N].display_name
    string    Topic display name, which will be the name of an email sender. Max.: 192 bytes. This parameter is left blank by default.
  smn_topics.[N].name
    string    Name of the topic. Enter 1 to 255 characters starting with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  smn_topics.[N].push_policy
    integer    SMN message push policy. Options: 0 and 1.
  smn_topics.[N].status
    integer    Status of the topic subscriber. 0: The topic has been deleted or the subscription list of this topic is empty. 1: The subscription object is in the subscribed state. 2: The subscription object is in the unsubscribed or canceled state.
  smn_topics.[N].topic_urn
    string    Unique resource identifier of the topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1665991889597,
  "notification_template": "aom.built-in.template.zh",
  "project_id": "2xxxxxxxxxxxxxxxxxxxxxxf",
  "rule_name": "1112222",
  "smn_topics": [
    {
      "display_name": "",
      "name": "gxxxxxt",
      "push_policy": 0,
      "status": 0,
      "topic_urn": "urn:smn:xxx:2xxxxxxxxxxxxxxxxxxxxxxf:gxxxxxt"
    }
  ],
  "time_zone": "xxx",
  "type": "1",
  "update_time": 1665991889597,
  "user_name": "kxxxxxxxt"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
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
