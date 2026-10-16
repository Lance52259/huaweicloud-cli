# UpdateAlarmNotifications

修改告警规则告警通知信息，告警策略&资源请使用对应接口

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/alarms/{{alarm_id}}/notifications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    **参数解释**：
    告警规则ID
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22位字母或数字。
    **默认取值**：
    不涉及。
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

1. 执行 `hcloud CES UpdateAlarmNotifications/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES UpdateAlarmNotifications/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "value"
      }
    ],
    "effective_timezone": "value",
    "notification_begin_time": "value",
    "notification_enabled": true,
    "notification_end_time": "value",
    "ok_notifications": [
      {
        "notification_list": [
          {}
        ],
        "type": "value"
      }
    ]
  },
  "path": {
    "alarm_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES UpdateAlarmNotifications/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notification_enabled
    boolean    **参数解释**：
    是否开启告警通知。    
    **取值范围**：
    布尔值。
    - true:开启。
    - false:关闭。
  alarm_notifications.[N].type
    string    **参数解释**：
    通知类型。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用，不推荐客户使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
  alarm_notifications.[N].notification_list.[N]
    array<string>    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  ok_notifications.[N].type
    string    **参数解释**：
    通知类型。
    **取值范围**：
    枚举值。
    - notification：通知组或主题订阅。
    - contact：云账号联系人。
    - contactGroup：（已废弃）通知组。
    - autoscaling：AS通知，只在AS中使用，不推荐客户使用。
    - groupwatch：已废弃，不推荐使用。
    - ecsRecovery：已废弃，不推荐使用。
    - iecAction：已废弃，不推荐使用。
  ok_notifications.[N].notification_list.[N]
    array<string>    **参数解释**：
    通知组、通知对象对应的SMN主题URN。
    **取值范围**：
    只能包含字母、数字、“-”、“_” 、“:”。
  notification_begin_time
    string    **参数解释**：
    告警通知开启时间。如 00:00   
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
  notification_end_time
    string    **参数解释**：
    告警通知关闭时间。如 08:00  
    **取值范围**：
    只能包含数字、“:”，长度为[1,64]个字符。
  effective_timezone
    string    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **取值范围**：
    长度为[1,16]个字符。
  notification_manner
    string    **参数解释**：
    告警的通知方式
    **取值范围**：
    - NOTIFICATION_GROUP: 通知组
    - TOPIC_SUBSCRIPTION: 主题订阅
    - NOTIFICATION_POLICY：通知策略
  notification_policy_ids.[N]
    array<string>    **参数解释**：
    通知策略ID
    **取值范围**：
    长度为[2,64]个字符。只能包含字母、数字、-
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_notifications": [
    {
      "notification_list": [
        "urn:smn:cn-north-7:65c438cab60xxxxxxx:CES_notification_group_MGj4AJ03X"
      ],
      "type": ""
    }
  ],
  "effective_timezone": "",
  "notification_begin_time": "00:00",
  "notification_enabled": true,
  "notification_end_time": "23:59",
  "notification_manner": "",
  "notification_policy_ids": null,
  "ok_notifications": [
    {
      "notification_list": [
        "urn:smn:cn-north-7:65c438cab60xxxxxxx:CES_notification_group_MGj4AJ03X"
      ],
      "type": ""
    }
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
