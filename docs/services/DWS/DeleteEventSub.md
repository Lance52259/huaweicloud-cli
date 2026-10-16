# DeleteEventSub

删除订阅的事件。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/event-subs/{{event_sub_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_sub_id
    required    string    path    **参数解释**：
    事件订阅ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS DeleteEventSub --cli-profile=profileName --project_id=value --event_sub_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    订阅ID。
    **取值范围**：
    不涉及。
  name
    string    **参数解释**：
    订阅名称。
    **取值范围**：
    不涉及。
  source_type
    string    **参数解释**：
    事件源类型。
    **取值范围**：
    - cluster：集群。
    - backup：快照。
    - disaster-recovery：容灾。
    - data.migration：数据迁移。
    - dws.ingestion：DwsIngestion。
  source_id
    string    **参数解释**：
    事件源ID。
    **取值范围**：
    不涉及。
  category
    string    **参数解释**：
    事件类别。
    **取值范围**：
    - management：管理。
    - monitor：监控。
    - security：安全。
  severity
    string    **参数解释**：
    事件级别。
    **取值范围**：
    不涉及。
  tag
    string    **参数解释**：
    事件标签。
    **取值范围**：
    不涉及。
  enable
    integer    **参数解释**：
    是否开启订阅。
    **取值范围**：
    1为开启，0为关闭。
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
    消息通知主题地址。
    **取值范围**：
    不涉及。
  notification_target_name
    string    **参数解释**：
    消息通知主题名称。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "management",
  "enable": 1,
  "id": "41eb162b-cd3b-4c66-88d0-0c2c17fdfc2b",
  "language": "zh-cn",
  "name": "dws-test-66",
  "name_space": "DWS",
  "notification_target": "urn:smn:cn-north-7:4cf650fd46704908aa071b4df2453e1e:dws-test-nodelete",
  "notification_target_name": "dws-test-nodelete",
  "notification_target_type": "SMN",
  "project_id": "4cf650fd46704908aa071b4df2453e1e",
  "severity": "normal,warning",
  "source_id": "",
  "source_type": "cluster",
  "tag": "",
  "time_zone": "GMT+08:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
