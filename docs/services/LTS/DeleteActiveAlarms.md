# DeleteActiveAlarms

该接口用于删除活动告警

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/alarms/sql-alarm/clear`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    domainId
  --events.[N].metadata.event_id
    required    string    body    告警id
  --events.[N].metadata.event_name
    required    string    body    告警名称
  --events.[N].metadata.event_severity
    required    string    body    告警级别
  --events.[N].metadata.event_subtype
    required    string    body    **参数解释：**
    告警类型。
    **取值范围：**
    - sql： sql告警
    - keywords：关键词告警
  --events.[N].metadata.event_type
    required    string    body    告警类型
  --events.[N].metadata.log_group_name
    required    string    body    日志组原始名称
  --events.[N].metadata.log_stream_name
    required    string    body    日志流原始名称
  --events.[N].metadata.lts_alarm_type
    required    string    body    告警规则类型(SQL/关键词)
  --events.[N].metadata.resource_id
    required    string    body    日志组/流名称
  --events.[N].metadata.resource_provider
    required    string    body    告警源
  --events.[N].metadata.resource_type
    required    string    body    资源类型
  --events.[N].starts_at
    required    integer    body    告警产生时间(时间戳)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS DeleteActiveAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS DeleteActiveAlarms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "events": [
      {
        "metadata": {
          "event_id": "value",
          "event_name": "value",
          "event_severity": "value",
          "event_subtype": "value",
          "event_type": "value",
          "log_group_name": "value",
          "log_stream_name": "value",
          "lts_alarm_type": "value",
          "resource_id": "value",
          "resource_provider": "value",
          "resource_type": "value"
        },
        "starts_at": 1
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS DeleteActiveAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
