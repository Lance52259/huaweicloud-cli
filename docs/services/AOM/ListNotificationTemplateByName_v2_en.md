# ListNotificationTemplateByName

This API is used to query a message template based on the template name.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v2/{{project_id}}/events/notification/template/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To query the message template of an enterprise project, enter the enterprise project ID.
    - To query the message templates of all enterprise projects, enter **all_granted_eps**.
    - If this parameter is not specified, the message template of the default enterprise project is returned.
  --name
    required    string    path    Message template name.
```

## Examples

```bash
hcloud AOM ListNotificationTemplateByName/v2 --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    integer    Time when a message template was created.
  desc
    string    Message template description.
  enterprise_project_id
    string    ID of the enterprise project to which the message template belongs.
  locale
    string    Message template language.
  modify_time
    integer    Time when a message template was modified.
  name
    string    Message template name.
  project_id
    string    ID of the project to which the message template belongs.
  source
    string    Message template source.
  templates
    string    Message template content.
    The content is escaped from JSON arrays consisting of the following parameters:
    
    |Name|Mandatory|Parameter Type|Description|
    |--|--|--|--|
    |content|Yes|String|Message template content. | 
    |subType|Yes|String|Notification mode. Options: email, SMS, and webhook. |
    |topic|No|String|Email subject. |
    |sendType|No|String|Message template format, which must be specified if **subType** is set to **webhook**. Options: HTML and JSON.  |
    |version |Yes|String| The default value is **v2**. |
  type.[N]
    array<string>    Message notification mode.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1685445932076,
  "desc": "",
  "enterprise_project_id": "0",
  "locale": "zh-cn",
  "modify_time": 1707011425355,
  "name": "530en",
  "project_id": "2a4****6cca****f837****91bf****f",
  "templates": "[{\"subType\":\"email\",\"version\":\"v2\",\"topic\":\"${region_name}[${event_severity}_${event_type}_${clear_type}] have a new alert at ${starts_at}.\",\"content\":\"\\nAlarm Name:${event_name_alias};\\nAlarm ID:${id};\\nOccurred:${starts_at};\\nEvent Severity:${event_severity};\\nAlarm Info:${alarm_info};\\nResource Identifier:${resources_new};\\nSuggestion:${alarm_fix_suggestion_zh};\"},{\"subType\":\"sms\",\"version\":\"v2\",\"content\":\"\\nAlarm Name:${event_name_alias};\\nAlarm ID:${id};\\nOccurred:${starts_at};\\nEvent Severity:${event_severity};\\nAlarm Info:${alarm_info};\\nResource Identifier:${resources_new};\\nSuggestion:${alarm_fix_suggestion_zh};\"},{\"subType\":\"wechat\",\"version\":\"v2\",\"content\":\"\u003e **Alarm Name:** ${event_name_alias}  \\n\u003e **Alarm ID:** ${id}  \\n\u003e **Occurred:** ${starts_at}  \\n\u003e **Event Severity:** ${event_severity}  \\n\u003e **Alarm Info:** ${alarm_info}  \\n\u003e **Resource Identifier:** ${resources_new}  \\n\u003e **Suggestion:** ${alarm_fix_suggestion_zh}\"},{\"subType\":\"dingding\",\"version\":\"v2\",\"content\":\"\u003e **Alarm Name:** ${event_name_alias}  \\n\\n\u003e **Alarm ID:** ${id}  \\n\\n\u003e **Occurred:** ${starts_at}  \\n\\n\u003e **Event Severity:** ${event_severity}  \\n\\n\u003e **Alarm Info:** ${alarm_info}  \\n\\n\u003e **Resource Identifier:** ${resources_new}  \\n\\n\u003e **Suggestion:** ${alarm_fix_suggestion_zh}\",\"sendType\":\"HTML\"},{\"subType\":\"webhook\",\"version\":\"v2\",\"content\":\"Notification Type:${event_type};\\nSeverity:${event_severity};\\nName:$event.metadata.event_name_alias;\\nOccurred:${starts_at};\\nSource:$event.metadata.resource_provider;\\nResource Type:$event.metadata.resource_type;\\nResource Identifier:${resources_new};\\nPossible Cause:${alarm_probableCause_zh};\\nAdditional Info:${message};\\nSuggestion:${alarm_fix_suggestion_zh};\",\"sendType\":\"HTML\"},{\"subType\":\"voice\",\"version\":\"v2\",\"topic\":\"\",\"content\":\"Notification Type:${event_type};  \\nSeverity:${event_severity};  \\nName:$event.metadata.event_name_alias;  \\nOccurred:${starts_at};  \\nSource:$event.metadata.resource_provider;  \\nResource Type:$event.metadata.resource_type;  \\nResource Identifier:${resources_new};  \\nPossible Cause:${alarm_probableCause_zh};  \\nAdditional Info:${message};  \\nSuggestion:${alarm_fix_suggestion_zh};\"},{\"subType\":\"espace\",\"version\":\"v2\",\"topic\":\"\",\"content\":\"Notification Type:${event_type};  \\nSeverity:${event_severity};  \\nName:$event.metadata.event_name_alias;  \\nOccurred:${starts_at};  \\nSource:$event.metadata.resource_provider;  \\nResource Type:$event.metadata.resource_type;  \\nResource Identifier:${resources_new};  \\nPossible Cause:${alarm_probableCause_zh};  \\nAdditional Info:${message};  \\nSuggestion:${alarm_fix_suggestion_zh};\"},{\"subType\":\"feishu\",\"version\":\"v2\",\"topic\":\"\",\"content\":\"**Alarm Name:** ${event_name_alias}  \\n\\n**Alarm ID:** ${id}  \\n\\n**Occurred:** ${starts_at}  \\n\\n**Event Severity:** ${event_severity}  \\n\\n**Alarm Info:** ${alarm_info}  \\n\\n**Resource Identifier:** ${resources_new}  \\n\\n**Suggestion:** ${alarm_fix_suggestion_zh}\"},{\"subType\":\"welink\",\"version\":\"v2\",\"topic\":\"\",\"content\":\"\\nAlarm Name:${event_name_alias};\\nAlarm ID:${id};\\nOccurred:${starts_at};\\nEvent Severity:${event_severity};\\nAlarm Info:${alarm_info};\\nResource Identifier:${resources_new};\\nSuggestion:${alarm_fix_suggestion_zh};\"}]",
  "type": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
