# CreateAlarmSub

创建订阅告警。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/alarm-subs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --time_zone
    required    string    body    **参数解释**：
    时区。
    **取值范围**：
    不涉及。
  --alarm_detail
    optional    string    body    **参数解释**：
    细粒度告警详细信息，规则为告警ID与告警级别用英文冒号分割，告警之间用逗号分割。当该字段不为空时，alarm_level字段需要设置为空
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CreateAlarmSub --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateAlarmSub --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alarm_detail": "string",
    "alarm_level": "string",
    "cluster_id": "string",
    "enable": 0,
    "name": "string",
    "notification_target": "string",
    "notification_target_name": "string",
    "notification_target_type": "string",
    "time_zone": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS CreateAlarmSub --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
      "alarm_id": "DWS_2000000031",
      "alarm_level": "important",
      "alarm_name": "DWS集群活跃会话数量使用率超阈值",
      "id": "011ceecb-4c09-47b7-8b19-d3ebd03f1f67",
      "name_space": "dws"
    },
    {
      "alarm_id": "DWS_2500000001",
      "alarm_level": "important",
      "alarm_name": "DWS集群schema使用率超阈值",
      "id": "2471e04b-b972-47d3-adbb-5500ddbb8f95",
      "name_space": "dws"
    }
  ],
  "alarm_level": "urgent,important,minor",
  "cluster_id": "52e42b4f-90de-40c2-91f6-31d7728f6a32",
  "enable": 1,
  "id": "273ce506-dad8-411c-92f9-be5004739b40",
  "language": "zh-cn",
  "name": "dws-test-12",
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
