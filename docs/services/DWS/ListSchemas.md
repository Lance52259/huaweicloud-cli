# ListSchemas

查询集群模式空间信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/databases/{{database_name}}/schemas`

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
  --database_name
    required    string    path    **参数解释**：
    数据库名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --keywords
    optional    string    query    **参数解释**：
    查询关键词。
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
  --sort_dir
    optional    string    query    **参数解释**：
    排序字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    ASC：表示按升序排序。
    DESC：表示按降序排序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    query    **参数解释**：
    排序字段。
    **约束限制**：
    不涉及。
    **取值范围**：
    schemaName：模式名称排序。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListSchemas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListSchemas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "keywords": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DWS ListSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schemas.[N].schema_name
    string    **参数解释**：
    集群模式名称。
    **取值范围**：
    不涉及。
  schemas.[N].database_name
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  schemas.[N].total_value
    integer    **参数解释**：
    集群模式使用空间总值。
    **取值范围**：
    不涉及。
  schemas.[N].perm_space
    integer    **参数解释**：
    集群模式空间阈值。
    **取值范围**：
    不涉及。
  schemas.[N].skew_percent
    number    **参数解释**：
    倾斜率。
    **取值范围**：
    不涉及。
  schemas.[N].min_value
    integer    **参数解释**：
    最小值。
    **取值范围**：
    不涉及。
  schemas.[N].max_value
    integer    **参数解释**：
    最大值。
    **取值范围**：
    不涉及。
  schemas.[N].min_dn
    string    **参数解释**：
    最小dn节点。
    **取值范围**：
    不涉及。
  schemas.[N].max_dn
    string    **参数解释**：
    最大cn节点。
    **取值范围**：
    不涉及。
  schemas.[N].dn_num
    integer    **参数解释**：
    dn节点数量。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "schemas": [
    {
      "database_name": "gaussdb",
      "dn_num": 3,
      "max_dn": "",
      "max_value": 0,
      "min_dn": "dn_6001_6002",
      "min_value": 0,
      "perm_space": -1,
      "schema_name": "gs_logical_cluster",
      "skew_percent": 0,
      "total_value": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
