# UpdateAlarmSub

更新订阅的告警。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/alarm-subs/{{alarm_sub_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_sub_id
    required    string    path    **参数解释**：
    告警订阅ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    告警订阅名称。
    **取值范围**：
    不涉及。
  --notification_target
    required    string    body    **参数解释**：
    消息主题地址。
    **取值范围**：
    不涉及。
  --notification_target_name
    required    string    body    **参数解释**：
    消息主题名称。
    **取值范围**：
    不涉及。
  --notification_target_type
    required    string    body    **参数解释**：
    消息主题类型。
    **取值范围**：
    - SMN：SMN类型
  --alarm_details.[N].alarm_id
    optional    string    body    **参数解释**： 
    告警定义ID。 
    **取值范围**：
    不涉及。
  --alarm_details.[N].alarm_level
    optional    string    body    **参数解释**： 
    告警级别。 
    **取值范围**： 
    不涉及。
  --alarm_details.[N].alarm_name
    optional    string    body    **参数解释**： 
    告警名称。 
    **取值范围**：
    不涉及。
  --alarm_details.[N].id
    optional    string    body    **参数解释**： 
    告警配置ID。 
    **取值范围**：
    不涉及。
  --alarm_details.[N].name_space
    optional    string    body    **参数解释**： 
    所属服务。 
    **取值范围**：
    不涉及。
  --alarm_level
    optional    string    body    **参数解释**：
    告警级别。
    **取值范围**：
    不涉及。
  --cluster_id
    optional    string    body    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  --enable
    optional    integer    body    **参数解释**：
    是否开启订阅。
    **取值范围**：
    不涉及。
  --language
    optional    string    body    **参数解释**：
    语言。
    **取值范围**：
    不涉及。
  --time_zone
    optional    string    body    **参数解释**：
    时区。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS UpdateAlarmSub --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS UpdateAlarmSub --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_details": [
      {
        "alarm_id": "value",
        "alarm_level": "value",
        "alarm_name": "value",
        "id": "value",
        "name_space": "value"
      }
    ],
    "alarm_level": "value",
    "cluster_id": "value",
    "enable": 1,
    "language": "value",
    "name": "value",
    "notification_target": "value",
    "notification_target_name": "value",
    "notification_target_type": "value",
    "time_zone": "value"
  },
  "path": {
    "alarm_sub_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateAlarmSub --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    告警订阅ID。
    **取值范围**：
    不涉及。
  name
    string    **参数解释**：
    告警订阅名称。
    **取值范围**：
    不涉及。
  enable
    integer    **参数解释**：
    是否开启订阅。
    **取值范围**：
    不涉及。
  alarm_level
    string    **参数解释**：
    告警级别。
    **取值范围**：
    不涉及。
  project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及。
  name_space
    string    **参数解释**：
    所属服务。
    **取值范围**：
    不涉及。
  notification_target
    string    **参数解释**：
    消息主题地址。
    **取值范围**：
    不涉及。
  notification_target_name
    string    **参数解释**：
    消息主题名称。
    **取值范围**：
    不涉及。
  notification_target_type
    string    **参数解释**：
    消息主题类型。
    **取值范围**：
    - SMN：SMN类型
  language
    string    **参数解释**：
    语言。
    **取值范围**：
    不涉及。
  time_zone
    string    **参数解释**：
    时区。
    **取值范围**：
    不涉及。
  cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  alarm_details.[N].id
    string    **参数解释**： 
    告警配置ID。 
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_id
    string    **参数解释**： 
    告警定义ID。 
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_name
    string    **参数解释**： 
    告警名称。 
    **取值范围**：
    不涉及。
  alarm_details.[N].name_space
    string    **参数解释**： 
    所属服务。 
    **取值范围**：
    不涉及。
  alarm_details.[N].alarm_level
    string    **参数解释**： 
    告警级别。 
    **取值范围**： 
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_details": [
    {
      "alarm_id": "dab83e14-a582-4748-a48c-d6b380e95fec",
      "alarm_level": "important",
      "alarm_name": "test",
      "id": "525178dc-f035-4fde-8dec-bb92e36a3e3f",
      "name_space": "dws"
    }
  ],
  "alarm_level": "important",
  "cluster_id": "3b1004d1-863a-4783-b9ed-9de933269b7e",
  "enable": 1,
  "id": "273ce506-dad8-411c-92f9-be5004739b40",
  "language": "zh-cn",
  "name": "dws-test-13",
  "name_space": "dws",
  "notification_target": "urn:smn:cn-north-7:4cf650fd46704908aa071b4df2453e1e:dws-test-nodelete",
  "notification_target_name": "dws-test-nodelete",
  "notification_target_type": "SMN",
  "project_id": "4cf650fd46704908aa071b4df2453e1e",
  "time_zone": "GMT+08:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
