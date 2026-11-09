# BatchUpdateOneClickAlarmPoliciesEnabledState

批量修改一键告警关联告警规则策略的启用状态

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/one-click-alarms/{{one_click_alarm_id}}/alarms/{{alarm_id}}/policies/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_type": "string",
    "alarm_policy_ids": [
      {}
    ],
    "enabled": true,
    "retain_when_all_disabled": false
  },
  "path": {
    "alarm_id": "value",
    "one_click_alarm_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES BatchUpdateOneClickAlarmPoliciesEnabledState/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
