# ShowNotificationTemplate

该接口用于查询单个通知模板

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{domain_id}}/lts/events/notification/template/{{template_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    账号id，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_name
    required    string    path    template_name
```

## 请求示例

```bash
hcloud LTS ShowNotificationTemplate --cli-profile=profileName --project_id=value --domain_id=value --template_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desc
    string    **参数解释：** 
    消息模板描述。
    **取值范围：** 
    不涉及。
  locale
    string    **参数解释：** 
    消息头语言，系统在发送消息时会默认添加消息头，中文如：“尊敬的用户...”；英文如：“Dear User...”。
    **取值范围：** 
    - zh-cn
    - en-us
  name
    string    **参数解释：** 
    消息模板名称。
    **取值范围：** 
    不涉及。
  source
    string    **参数解释：** 
    消息模板来源。
    **取值范围：** 
    不涉及。
  templates
    array    **参数解释：** 
    不同通知渠道下消息模板的详细信息。
  templates.content
    string    **参数解释：** 
    对应通知渠道的消息模板正文，$符号后所跟变量仅支持以下变量，根据不同告警类型（关键词告警和sql告警），所支持的变量亦不相同。目前两种告警类型有共同变量如下：
    告警级别：${event_severity};
    发生时间：${starts_at};
    告警源：$event.metadata.resource_provider;
    资源类型：$event.metadata.resource_type;
    资源标识：${resources};
    统计类型：关键词统计;
    表达式：$event.annotations.condition_expression;
    当前值: $event.annotations.current_value;
    统计周期：$event.annotations.frequency;
    关键词告警特有变量：
    查询时间：$event.annotations.results[0].time;
    查询日志：$event.annotations.results[0].raw_results;
    sql告警特有变量：
    日志组/流名称：$event.annotations.results[0].resource_id;
    查询语句：$event.annotations.results[0].sql;
    查询时间：$event.annotations.results[0].time;
    查询URL：$event.annotations.results[0].url;
    查询日志：$event.annotations.results[0].raw_results; 
    告警级别：${event_severity};
    发生时间：${starts_at};
    告警源：$event.metadata.resource_provider;
    资源类型：$event.metadata.resource_type;
    资源标识：${resources};
    统计类型：关键词统计;
    表达式：$event.annotations.condition_expression;
    当前值: $event.annotations.current_value;
    统计周期：$event.annotations.frequency;
    关键词告警特有变量：
    查询时间：$event.annotations.results[0].time;
    查询日志：$event.annotations.results[0].raw_results;
    sql告警特有变量：
    日志组/流名称：$event.annotations.results[0].resource_id;
    查询语句：$event.annotations.results[0].sql;
    查询时间：$event.annotations.results[0].time;
    查询URL：$event.annotations.results[0].url;
    查询日志：$event.annotations.results[0].raw_results; 
    
    >变量后面的分号";"为英文符号，必须添加，否则模板会出现替换失败的情况。
    
    **取值范围：** 
    不涉及。
  templates.sendType
    string    **参数解释：** 
    当消息模板类型为webhook时生效，决定该消息的渲染方式。
    **取值范围：** 
    - HTML
    - JSON
  templates.sub_type
    string    **参数解释：** 
    消息模板的通知渠道。
    **取值范围：** 
    - sms
    - dingding
    - wechat
    - webhook
    - email
    - voice
    - feishu
    - welink
  templates.topic
    string    **参数解释：** 
    邮件主题。通知渠道为邮件时生效，即sub_type=email。
    **取值范围：** 
    不涉及。
  templates.version
    string    **参数解释：** 
    消息模板的适用版本。
    **取值范围：** 
     v1：标识为LTS的消息模板。
  type
    array    **参数解释：** 
    消息通知方式。
    **取值范围：** 
    - sms
    - dingding
    - wechat
    - webhook
    - email
    - voice
    - feishu
    - welink
  create_time
    integer    创建时间，为毫秒时间戳
  modify_time
    integer    更新时间，为毫秒时间戳
  project_id
    string    项目ID，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "desc": "string",
  "locale": "string",
  "modify_time": 0,
  "name": "string",
  "project_id": "string",
  "source": "string",
  "templates": [
    {
      "content": "string",
      "sendType": "string",
      "sub_type": "string",
      "topic": "string",
      "version": "string"
    }
  ],
  "type": [
    "string"
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2018",
  "error_msg": "Failed to get notification template."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
