# CreateNotificationTemplate

该接口用于创建通知模板，目前每个帐户最多可以创建共100个通知模板，创建后名称不可修改。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    租户id，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --locale
    required    string    body    语言，必填，目前可填zh-cn和en-us
  --name
    required    string    body    通知规则名称，必填，只含有汉字、数字、字母、下划线、中划线，不能以下划线等特殊符号开头和结尾，长度为 1 - 100，创建后不可修改
  --source
    required    string    body    模板来源，目前必填为LTS，否则会筛选不出来
  --templates.[N].content
    required    string    body    子模版正文，$符号后所跟变量仅支持以下变量，根据不同告警类型（关键词告警和sql告警），所支持的变量亦不相同。
    目前两种告警类型有共同变量如下：告警级别：${event_severity};发生时间：${starts_at};告警源：$event.metadata.resource_provider;资源类型：$event.metadata.resource_type;资源标识：${resources};统计类型：关键词统计;表达式：$event.annotations.condition_expression;当前值: $event.annotations.current_value;统计周期：$event.annotations.frequency;
    关键词告警特有变量：查询时间：$event.annotations.results[0].time;查询日志：$event.annotations.results[0].raw_results;
    sql告警特有变量：日志组/流名称：$event.annotations.results[0].resource_id;查询语句：$event.annotations.results[0].sql;查询时间：$event.annotations.results[0].time;查询URL：$event.annotations.results[0].url;查询日志：$event.annotations.results[0].raw_results;
    变量后面的分号";"为英文符号，必须添加，否则模板会出现替换失败的情况
  --templates.[N].sub_type
    required    string    body    模板子类型，只支持以下5种类型：sms,dingding,wechat,webhook,email
  --desc
    optional    string    body    模板描述，必填，只含有汉字、数字、字母、下划线不能以下划线开头和结尾，长度为0--1024
  --templates.[N].topic
    optional    string    body    邮件主题,只有sub_type=email时生效
  --type.[N]
    optional    array<string>    body    保留字段，非必填，只支持sms（短信），dingding（钉钉），wechat（企业微信），email（邮件）和webhook（网络钩子）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateNotificationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateNotificationTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desc": "这是一个描叙",
    "locale": "zh-cn",
    "name": "keywords_template",
    "source": "LTS",
    "templates": [
      {
        "content": "告警级别：${event_severity};\n发生时间：${starts_at};\n告警源：$event.metadata.resource_provider;\n资源类型：$event.metadata.resource_type;\n资源标识：${resources};\n统计类型：关键词统计;\n表达式：$event.annotations.condition_expression;\n当前值: $event.annotations.current_value;\n统计周期：$event.annotations.frequency;\n查询时间：$event.annotations.results[0].time;\n查询日志：$event.annotations.results[0].raw_results;",
        "sub_type": "email",
        "topic": "value"
      }
    ],
    "type": [
      {}
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desc": "string",
  "locale": "string",
  "name": "string",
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.2014",
  "error_msg": "desc is invalid!"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2014",
  "error_msg": "Failed to create notification template."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
