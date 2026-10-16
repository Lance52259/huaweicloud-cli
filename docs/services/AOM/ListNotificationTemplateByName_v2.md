# ListNotificationTemplateByName

该接口用于根据消息通知模板名称查询消息通知模板。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/events/notification/template/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    - 查询单个企业项目下通知消息模板列表，填写企业项目id。
    - 查询所有企业项目下通知消息模板列表，填写“all_granted_eps”。
    - 不填，查询默认企业项目下通知消息模板列表。
  --name
    required    string    path    消息通知模板名称。
```

## 请求示例

```bash
hcloud AOM ListNotificationTemplateByName/v2 --cli-profile=profileName --project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    消息通知模板创建时间。
  desc
    string    消息通知模板描述。
  enterprise_project_id
    string    消息通知模板所属企业项目id。
  locale
    string    消息通知模板语言。
  modify_time
    integer    消息通知模板修改时间。
  name
    string    消息通知模板名称。
  project_id
    string    消息通知模板所属项目id。
  source
    string    消息通知模板来源。
  templates
    string    消息通知模板内容。
    消息通知模板内容为json字符串，具体内容是由下列参数拼接成json数组后转义而来。
    
    | 名称 |是否必选  |参数类型  |说明  |
    |--|--|--|--|
    |content  |是  |string  |消息模板内容。| 
    |subType  |是  |string  |消息模板发送类型，支持：email，sms，webhook。|
    | topic | 否 | string |邮件主题。|
    | sendType |否  |string  |当消息模板发送类型为“webhook”时需要指定消息模板格式，支持：HTML、JSON。  |
    | version |是  |string  |默认为v2。 |
  type.[N]
    array<string>    消息通知方式。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
