# UpdateResourceGroupAssociationAlarmTemplate

提交资源分组批量关联自定义告警模板异步任务，由异步任务覆盖性创建告警规则。每个用户创建处于待执行状态的异步任务数量上限为100个，单个资源分组仅可有1个未完成的任务。

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/resource-groups/{{group_id}}/alarm-templates/async-association`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字
    **默认取值**
    不涉及
  --notification_enabled
    required    boolean    body    **参数解释**：
    是否开启告警通知。说明：若notification_enabled为true，对应的alarm_notifications、ok_notifications至少有一个不能为空。   
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
    **默认取值**：
    true
  --template_ids.[N]
    required    array<string>    body    **参数解释**：
    告警模板的ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。          
    **默认取值**：
    不涉及。
  --alarm_notifications.[N].notification_list.[N]
    optional    array<string>    body    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --alarm_notifications.[N].type
    optional    string    body    **参数解释**：
    通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
    **默认取值**：
    不涉及。
  --effective_timezone
    optional    string    body    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含小写字母、数字、“-”。0 代表默认企业项目ID        
    **默认取值**：
    不涉及。
  --notice_type_notification_template_list.[N].alarm_notification_template_id
    optional    string    body    **参数解释**：
    通知模板id
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[3,64]个字符。
    **默认取值**：
    不涉及
  --notice_type_notification_template_list.[N].alarm_notification_template_name
    optional    string    body    **参数解释**：
    通知模板名
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,200]个字符。
    **默认取值**：
    不涉及
  --notice_type_notification_template_list.[N].notice_type
    optional    string    body    通知类型, sms(短信)/email/http(s)/smn/welink/dingding(钉钉)/wechat(微信)/feishu(飞书)/wecomgroup(微信企业版)
  --notification_begin_time
    optional    string    body    **参数解释**：
    告警通知开启时间。如 00:00   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  --notification_end_time
    optional    string    body    **参数解释**：
    告警通知关闭时间。如 08:00 
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。          
    **默认取值**：
    不涉及。
  --notification_manner
    optional    string    body    **参数解释**：
    通知方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。取值为NOTIFICATION_GROUP、TOPIC_SUBSCRIPTION、NOTIFICATION_POLICY
    - NOTIFICATION_GROUP: 通知组
    - TOPIC_SUBSCRIPTION: 主题订阅
    - NOTIFICATION_POLICY: 通知策略
    **默认取值**：
    不涉及。
  --notification_policy_ids.[N]
    optional    array<string>    body    **参数解释**：
    通知策略ID
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    **默认取值**：
    不涉及
  --ok_notifications.[N].notification_list.[N]
    optional    array<string>    body    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。    
    **默认取值**：
    不涉及。
  --ok_notifications.[N].type
    optional    string    body    **参数解释**：
    通知类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "effective_timezone": "GMT-08:00",
    "enterprise_project_id": "a9d919b7-0456-4bb8-b470-6a23b64f4f7e",
    "notice_type_notification_template_list": [
      {
        "alarm_notification_template_id": "string",
        "alarm_notification_template_name": "string",
        "notice_type": "sms"
      }
    ],
    "notification_begin_time": "00:00",
    "notification_enabled": true,
    "notification_end_time": "23:59",
    "notification_manner": "NOTIFICATION_GROUP",
    "notification_policy_ids": [
      {}
    ],
    "ok_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "notification"
      }
    ],
    "template_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES UpdateResourceGroupAssociationAlarmTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    **参数解释**
    资源分组ID。
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字
  template_ids.[N]
    array<string>    **参数解释**：
    告警模板的ID。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "rg1619578505263QkW3b66yo",
  "template_ids": [
    "at1628592157541dB1klWgY6",
    "at1625452115254dB1kllll3"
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
