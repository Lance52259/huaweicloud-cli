# ListEvents

查询事件列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    1000
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListEvents --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].category
    string    **参数解释**：
    事件类别。
    **取值范围**：
    不涉及。
  events.[N].description
    string    **参数解释**：
    事件描述。
    **取值范围**：
    不涉及。
  events.[N].event_id
    string    **参数解释**：
    事件ID。
    **取值范围**：
    不涉及。
  events.[N].name
    string    **参数解释**：
    事件定义名称。
    **取值范围**：
    不涉及。
  events.[N].display_name
    string    **参数解释**：
    事件显示名称。
    **取值范围**：
    不涉及。
  events.[N].name_space
    string    **参数解释**：
    所属服务。
    **取值范围**：
    不涉及。
  events.[N].severity
    string    **参数解释**：
    事件级别。
    **取值范围**：
    不涉及。
  events.[N].source_type
    string    **参数解释**：
    事件源类别。
    **取值范围**：
    - cluster：集群。
    - backup：快照。
    - disaster-recovery：容灾。
    - data.migration：数据迁移。
    - dws.ingestion：DwsIngestion。
  events.[N].occur_time
    integer    **参数解释**：
    时间。
    **取值范围**：
    不涉及。
  events.[N].project_id
    string    **参数解释**：
    租户凭证ID。
    **取值范围**：
    不涉及。
  events.[N].source_id
    string    **参数解释**：
    事件源ID。
    **取值范围**：
    不涉及。
  events.[N].source_name
    string    **参数解释**：
    事件源名称。
    **取值范围**：
    不涉及。
  events.[N].status
    integer    **参数解释**：
    状态。
    **取值范围**：
    - 1：已保存。
    - 2：已处理。
  events.[N].subject
    string    **参数解释**：
    事件主题。
    **取值范围**：
    不涉及。
  events.[N].context
    string    **参数解释**：
    事件信息。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    事件总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "events": [
    {
      "category": "management",
      "context": "集群test-ty-820-1006删除成功",
      "description": "集群%s删除成功",
      "display_name": "集群删除成功",
      "event_id": "f63ccf96-e3e0-474a-835a-fd1a779f68bd",
      "name": "deleteClusterSuccess",
      "name_space": "dws",
      "occur_time": 1664331248330,
      "project_id": "4cf650fd46704908aa071b4df2453e1e",
      "severity": "normal",
      "source_id": "9defa0ce-b11c-47b2-abbc-5cad09ced772",
      "source_name": "test-ty-820-1006",
      "source_type": "cluster",
      "status": 2,
      "subject": "DWS服务事件通知"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
