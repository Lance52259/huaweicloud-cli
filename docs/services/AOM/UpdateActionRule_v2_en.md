# UpdateActionRule

This API is used to modify an alarm action rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/alert/action-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notification_template
    required    string    body    Message template.
  --project_id
    required    string    body    Project ID.
  --rule_name
    required    string    body    Rule name. 
    Enter a maximum of 100 characters and do not start or end with a special character. Only letters, digits, and underscores (_) are allowed.
  --smn_topics.[N].name
    required    string    body    Name of the topic. Enter 1 to 255 characters starting with a letter or digit. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --smn_topics.[N].push_policy
    required    integer    body    SMN message push policy. Options: 0 and 1.
  --smn_topics.[N].topic_urn
    required    string    body    Unique resource identifier of the topic.
  --type
    required    string    body    Action type. Default: Notification.
  --user_name
    required    string    body    Member account name.
  --create_time
    optional    integer    body    Creation time.
  --desc
    optional    string    body    Rule description. 
    Enter a maximum of 1024 characters and do not start or end with an underscore (\_). Only digits, letters, underscores (\_), asterisk (*), and spaces are allowed.
  --smn_topics.[N].display_name
    optional    string    body    Topic display name, which will be the name of an email sender. Max.: 192 bytes. This parameter is left blank by default.
  --smn_topics.[N].status
    optional    integer    body    Status of the topic subscriber. 0: The topic has been deleted or the subscription list of this topic is empty. 1: The subscription object is in the subscribed state. 2: The subscription object is in the unsubscribed or canceled state.
  --time_zone
    optional    string    body    Time zone.
  --update_time
    optional    integer    body    Modification time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM UpdateActionRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateActionRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_time": 0,
    "desc": "string",
    "notification_template": "string",
    "project_id": "string",
    "rule_name": "string",
    "smn_topics": [
      {
        "display_name": "string",
        "name": "string",
        "push_policy": 0,
        "status": 0,
        "topic_urn": "string"
      }
    ],
    "time_zone": "string",
    "type": "1",
    "update_time": 0,
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM UpdateActionRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.08019006",
  "error_msg": "The action rule does not exist",
  "trace_id": ""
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
