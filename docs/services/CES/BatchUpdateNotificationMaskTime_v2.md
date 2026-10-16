# BatchUpdateNotificationMaskTime

批量修改告警通知屏蔽规则的屏蔽时间

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notification-masks/batch-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --mask_type
    required    string    body    **参数解释**：
    屏蔽类型。         
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为START_END_TIME、FOREVER_TIME、CYCLE_TIME
    - START_END_TIME：按起止时间屏蔽。
    - FOREVER_TIME：永久时间屏蔽。
    - CYCLE_TIME：按周期时间屏蔽。          
    **默认取值**：
    不涉及。
  --notification_mask_ids.[N]
    required    array<string>    body    **参数解释**：
    屏蔽规则ID
    **约束限制**：
    不涉及
    **取值范围**：
    以nm开头，后跟[0,62]位字母或数字。
    **默认取值**：
    不涉及
  --effective_timezone
    optional    string    body    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  --end_date
    optional    string    body    **参数解释**：
    屏蔽截止日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  --end_time
    optional    string    body    **参数解释**：
    屏蔽截止时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
  --start_date
    optional    string    body    **参数解释**：
    屏蔽起始日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  --start_time
    optional    string    body    **参数解释**：
    屏蔽起始时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES BatchUpdateNotificationMaskTime/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchUpdateNotificationMaskTime/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "effective_timezone": "value",
    "end_date": "value",
    "end_time": "value",
    "mask_type": "value",
    "notification_mask_ids": [
      {}
    ],
    "start_date": "value",
    "start_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchUpdateNotificationMaskTime/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
