# DeleteActiveAlarms

该接口用于删除活动告警

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/alarms/sql-alarm/clear`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud LTS DeleteActiveAlarms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS DeleteActiveAlarms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud LTS DeleteActiveAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
