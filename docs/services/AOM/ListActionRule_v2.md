# ListActionRule

获取告警行动规则列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alert/action-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud AOM ListActionRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action_rules.[N].rule_name
    string    规则名称
    只含有汉字数字、字母、下划线，不能以下划线等特殊符号开头和结尾，长度为 1 - 100
  action_rules.[N].project_id
    string    项目ID
  action_rules.[N].user_name
    string    子账号名称
  action_rules.[N].desc
    string    规则描述。规则描述长度为0到1024个字符，并且只能是数字、字母、特殊字符（_*）、空格和中文组成，不能以下划线开头和结尾。
  action_rules.[N].type
    string    规则类型。"1"：通知，"2"：用户
  action_rules.[N].notification_template
    string    消息模板
  action_rules.[N].create_time
    integer    创建时间
  action_rules.[N].update_time
    integer    修改时间
  action_rules.[N].time_zone
    string    时区
  action_rules.[N].smn_topics.[N].display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示。显示名的长度为192byte或64个中文。默认值为空。
  action_rules.[N].smn_topics.[N].name
    string    创建topic的名字。Topic名称只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度为1到255个字符。
  action_rules.[N].smn_topics.[N].push_policy
    integer    SMN消息推送策略。取值为0或1
  action_rules.[N].smn_topics.[N].status
    integer    topic中订阅者的状态。0:主题已删除或主题下订阅列表为空。1:主题下的订阅列表存在状态为“已订阅”的订阅信息。2:主题下的订阅信息状态处于“未订阅”或“已取消”。
  action_rules.[N].smn_topics.[N].topic_urn
    string    Topic的唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_rules": [
    {
      "create_time": 1665991889597,
      "desc": "",
      "notification_template": "aom.built-in.template.zh",
      "project_id": "2xxxxxxxxxxxxxxxxxxxxxf",
      "rule_name": "1112222",
      "smn_topics": [
        {
          "display_name": "",
          "name": "gcmtest",
          "push_policy": 0,
          "status": 0,
          "topic_urn": "urn:smn:xxx:2xxxxxxxxxxxxxxxxxxxxxf:gcmtest"
        }
      ],
      "time_zone": "xxx",
      "type": "1",
      "update_time": 1665991889597,
      "user_name": "kxxxxxt"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
