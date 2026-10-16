# BatchUpdateOneClickAlarmPoliciesEnabledState

批量修改一键告警关联告警规则策略的启用状态

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/alarms/{{alarm_id}}/policies/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    **参数解释**
    告警规则ID
    **约束限制**
    不涉及
    **取值范围**
    以al开头，后跟22个数字或字母。
    **默认取值**
    不涉及
  --one_click_alarm_id
    required    string    path    **参数解释**
    一键告警ID
    **约束限制**
    不涉及
    **取值范围**
    长度为1到64字符，只能包含字母数字
    **默认取值**
    不涉及
  --alarm_policy_ids.[N]
    required    array<string>    body    **参数解释**：
    告警策略ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,64]个字符，只能包含字母、数字、-
    **默认取值**：
    不涉及。
  --enabled
    required    boolean    body    **参数解释**
    是否启用告警策略
    **约束限制**
    不涉及
    **取值范围**
    - true:开启
    - false:关闭
    **默认取值**
    true
  --action_type
    optional    string    body    **参数解释**
    当传此参数时，将会批量停用一键告警规则
    **约束限制**
    不涉及
    **取值范围**
    - disable: 表示将会批量停用一键告警规则
    **默认取值**
    不涉及
  --retain_when_all_disabled
    optional    boolean    body    **参数解释**
    一键告警中的规则全部被停用时是否保留规则信息
    **约束限制**
    不涉及
    **取值范围**
    - true:保留规则信息
    - false:不保留规则信息
    **默认取值**
    false
```

## 请求示例

1. 执行 `hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_type": "value",
    "alarm_policy_ids": [
      {}
    ],
    "enabled": true,
    "retain_when_all_disabled": true
  },
  "path": {
    "alarm_id": "value",
    "one_click_alarm_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_policy_ids.[N]
    array<string>    **参数解释**：
    告警策略ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,64]个字符，只能包含字母、数字、-
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_policy_ids": [
    "alxdxxxdsw12321321"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
