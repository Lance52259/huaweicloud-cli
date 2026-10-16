# ListEvent2alarmRule

查询事件类告警规则列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/event2alarm-rule`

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
hcloud AOM ListEvent2alarmRule/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].user_id
    string    用户项目id
  [N].name
    string    规则名称。规则名称包含大小写字母，数字，特殊字符（_-）和汉字组成，不能以特殊字符开头或结尾，最大长度为100。
  [N].description
    string    规则描述。描述包含大小写字母，数字，特殊字符（_-<>=,.）和汉字组成，不能以下划线、中划线开头结尾，最大长度为1024。
  [N].create_time
    integer    创建时间
  [N].update_time
    integer    更新时间
  [N].resource_provider
    string    事件源
  [N].metadata.customField.[N]
    array<string>    用户自定义标签
  [N].enable
    boolean    规则是否启用
  [N].trigger_policies.[N].id
    integer    自增编号
  [N].trigger_policies.[N].name
    string    事件名称
  [N].trigger_policies.[N].trigger_type
    string    触发类型。accumulative: 累计触发，immediately: 立即触发
  [N].trigger_policies.[N].period
    integer    触发周期
  [N].trigger_policies.[N].operator
    string    比较符
  [N].trigger_policies.[N].count
    integer    触发次数
  [N].trigger_policies.[N].level
    string    告警等级
  [N].alarm_type
    string    告警类型。notification：直接告警。denoising：告警降噪。
  [N].action_rule
    string    告警行动规则
  [N].inhibit_rule
    string    告警抑制规则
  [N].route_group_rule
    string    告警分组规则
  [N].event_names.[N]
    array<string>    事件名称
  [N].migrated
    boolean    是否迁移到2.0
  [N].topics.[N].display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示。显示名的长度为192byte或64个中文。默认值为空。
  [N].topics.[N].name
    string    创建topic的名字。Topic名称只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度为1到255个字符。
  [N].topics.[N].push_policy
    integer    SMN消息推送策略。取值为0或1
  [N].topics.[N].status
    integer    topic中订阅者的状态。0:主题已删除或主题下订阅列表为空。1:主题下的订阅列表存在状态为“已订阅”的订阅信息。2:主题下的订阅信息状态处于“未订阅”或“已取消”。
  [N].topics.[N].topic_urn
    string    Topic的唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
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
