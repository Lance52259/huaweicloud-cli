# AddEvent2alarmRule

新增一条事件类告警规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/event2alarm-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action_rule
    required    string    body    告警行动规则
  --alarm_type
    required    string    body    告警类型。notification：直接告警。denoising：告警降噪。
  --create_time
    required    integer    body    创建时间
  --enable
    required    boolean    body    规则是否启用
  --name
    required    string    body    规则名称。规则名称包含大小写字母，数字，特殊字符（_-）和汉字组成，不能以特殊字符开头或结尾，最大长度为100。
  --user_id
    required    string    body    用户项目id
  --description
    optional    string    body    规则描述。描述包含大小写字母，数字，特殊字符（_-<>=,.）和汉字组成，不能以下划线、中划线开头结尾，最大长度为1024。
  --event_names.[N]
    optional    array<string>    body    事件名称
  --inhibit_rule
    optional    string    body    告警抑制规则
  --metadata.customField.[N]
    optional    array<string>    body    用户自定义标签
  --migrated
    optional    boolean    body    是否迁移到2.0
  --resource_provider
    optional    string    body    事件源
  --route_group_rule
    optional    string    body    告警分组规则
  --topics.[N].display_name
    optional    string    body    Topic的显示名，推送邮件消息时，作为邮件发件人显示。显示名的长度为192byte或64个中文。默认值为空。
  --topics.[N].name
    optional    string    body    创建topic的名字。Topic名称只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度为1到255个字符。
  --topics.[N].push_policy
    optional    integer    body    SMN消息推送策略。取值为0或1
  --topics.[N].status
    optional    integer    body    topic中订阅者的状态。0:主题已删除或主题下订阅列表为空。1:主题下的订阅列表存在状态为“已订阅”的订阅信息。2:主题下的订阅信息状态处于“未订阅”或“已取消”。
  --topics.[N].topic_urn
    optional    string    body    Topic的唯一的资源标识。
  --trigger_policies.[N].count
    optional    integer    body    触发次数
  --trigger_policies.[N].id
    optional    integer    body    自增编号
  --trigger_policies.[N].level
    optional    string    body    告警等级
  --trigger_policies.[N].name
    optional    string    body    事件名称
  --trigger_policies.[N].operator
    optional    string    body    比较符
  --trigger_policies.[N].period
    optional    integer    body    触发周期
  --trigger_policies.[N].trigger_type
    optional    string    body    触发类型。accumulative: 累计触发，immediately: 立即触发
  --update_time
    optional    integer    body    更新时间
```

## 请求示例

1. 执行 `hcloud AOM AddEvent2alarmRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM AddEvent2alarmRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_rule": "value",
    "alarm_type": "value",
    "create_time": 1,
    "description": "value",
    "enable": true,
    "event_names": [
      {}
    ],
    "inhibit_rule": "value",
    "metadata": {
      "customField": [
        {}
      ]
    },
    "migrated": true,
    "name": "value",
    "resource_provider": "value",
    "route_group_rule": "value",
    "topics": [
      {
        "display_name": "value",
        "name": "value",
        "push_policy": 1,
        "status": 1,
        "topic_urn": "value"
      }
    ],
    "trigger_policies": [
      {
        "count": 1,
        "id": 1,
        "level": "value",
        "name": "value",
        "operator": "value",
        "period": 1,
        "trigger_type": "value"
      }
    ],
    "update_time": 1,
    "user_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM AddEvent2alarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
" "
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.02011400",
  "error_msg": "actionRule is invalid!",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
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
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": "8fb508e9e31b44279016f708e1c60e4c"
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
