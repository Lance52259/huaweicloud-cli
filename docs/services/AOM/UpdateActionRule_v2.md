# UpdateActionRule

修改告警行动规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/alert/action-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --notification_template
    required    string    body    消息模板
  --project_id
    required    string    body    项目ID
  --rule_name
    required    string    body    规则名称
    只含有汉字数字、字母、下划线，不能以下划线等特殊符号开头和结尾，长度为 1 - 100
  --smn_topics.[N].name
    required    string    body    创建topic的名字。Topic名称只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度为1到255个字符。
  --smn_topics.[N].push_policy
    required    integer    body    SMN消息推送策略。取值为0或1
  --smn_topics.[N].topic_urn
    required    string    body    Topic的唯一的资源标识。
  --type
    required    string    body    规则类型。"1"：通知，"2"：用户
  --user_name
    required    string    body    子账号名称
  --create_time
    optional    integer    body    创建时间
  --desc
    optional    string    body    规则描述。规则描述长度为0到1024个字符，并且只能是数字、字母、特殊字符（_*）、空格和中文组成，不能以下划线开头和结尾。
  --smn_topics.[N].display_name
    optional    string    body    Topic的显示名，推送邮件消息时，作为邮件发件人显示。显示名的长度为192byte或64个中文。默认值为空。
  --smn_topics.[N].status
    optional    integer    body    topic中订阅者的状态。0:主题已删除或主题下订阅列表为空。1:主题下的订阅列表存在状态为“已订阅”的订阅信息。2:主题下的订阅信息状态处于“未订阅”或“已取消”。
  --time_zone
    optional    string    body    时区
  --update_time
    optional    integer    body    修改时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM UpdateActionRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdateActionRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM UpdateActionRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.08019006",
  "error_msg": "The action rule does not exist",
  "trace_id": ""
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
