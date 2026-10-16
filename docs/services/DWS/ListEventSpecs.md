# ListEventSpecs

查询事件配置。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/event-specs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**：
    事件类别。
    **约束限制**：
    不涉及。
    **取值范围**：
    - management：管理。
    - monitor：监控。
    - security：安全。
    
    **默认取值**：
    不涉及。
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
  --severity
    optional    string    query    **参数解释**：
    事件级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --source_type
    optional    string    query    **参数解释**：
    事件源类别。
    **约束限制**：
    不涉及。
    **取值范围**：
    - cluster：集群。
    - backup：快照。
    - disaster-recovery：容灾。
    - data.migration：数据迁移。
    - dws.ingestion：DwsIngestion。
    
    **默认取值**：
    不涉及。
  --spec_name
    optional    string    query    **参数解释**：
    事件配置名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --tag
    optional    string    query    **参数解释**：
    事件标签。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListEventSpecs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListEventSpecs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "limit": "value",
    "offset": "value",
    "severity": "value",
    "source_type": "value",
    "spec_name": "value",
    "tag": "value"
  }
}
```

```bash
hcloud DWS ListEventSpecs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    事件配置总数。
    **取值范围**：
    大于等于0。
  event_specs.[N].id
    string    **参数解释**：
    事件配置ID。
    **取值范围**：
    不涉及。
  event_specs.[N].name
    string    **参数解释**：
    事件配置定义名称。
    **取值范围**：
    不涉及。
  event_specs.[N].display_name
    string    **参数解释**：
    事件配置显示名称。
    **取值范围**：
    不涉及。
  event_specs.[N].description
    string    **参数解释**：
    事件配置描述。
    **取值范围**：
    不涉及。
  event_specs.[N].subject
    string    **参数解释**：
    事件主题。
    **取值范围**：
    不涉及。
  event_specs.[N].category
    string    **参数解释**：
    事件类别。
    **取值范围**：
    - management：管理。
    - monitor：监控。
    - security：安全。
  event_specs.[N].severity
    string    **参数解释**：
    事件级别。
    **取值范围**：
    不涉及。
  event_specs.[N].source_type
    string    **参数解释**：
    事件源类型。
    **取值范围**：
    - cluster：集群。
    - backup：快照。
    - disaster-recovery：容灾。
    - data.migration：数据迁移。
    - dws.ingestion：DwsIngestion。
  event_specs.[N].name_space
    string    **参数解释**：
    所属服务。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "event_specs": [
    {
      "category": "management",
      "description": "配置集群%s的MRS外部数据源成功",
      "display_name": "配置集群的MRS外部数据源成功",
      "id": "fa6e1502-9d08-48c7-900c-26d3b5bd6078",
      "name": "configureMRSExtDataSourcesSuccess",
      "name_space": "dws",
      "severity": "normal",
      "source_type": "cluster",
      "subject": "DWS服务事件通知"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
