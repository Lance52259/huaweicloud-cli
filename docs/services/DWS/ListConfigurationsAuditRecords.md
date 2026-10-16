# ListConfigurationsAuditRecords

查询参数修改审计记录。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/configurations/audit-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --action_time
    optional    integer    query    **参数解释**：
    任务时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --filter
    optional    string    query    **参数解释**：
    过滤内容。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --filter_by
    optional    string    query    **参数解释**：
    过滤配置信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud DWS ListConfigurationsAuditRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListConfigurationsAuditRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_time": 1,
    "filter": "value",
    "filter_by": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DWS ListConfigurationsAuditRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].id
    string    **参数解释**：
    记录ID。
    **取值范围**：
    不涉及。
  records.[N].operator
    string    **参数解释**：
    操作名称。
    **取值范围**：
    不涉及。
  records.[N].start_time
    string    **参数解释**：
    开始时间。
    **取值范围**：
    不涉及。
  records.[N].end_time
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
  records.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - Applying：应用中；
    - In-Sync：已同步；
    - Pending-Reboot：待重启；
  records.[N].failed_reason
    string    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "end_time": "2026-07-06T08:13:40.000Z",
      "failed_reason": "success",
      "id": "1",
      "operator": "dws_vb",
      "start_time": "2026-07-06T08:13:23.000Z",
      "status": "In-Sync"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
