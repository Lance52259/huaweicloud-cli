# ListSecuritySensitiveDataDetails

查询敏感数据发现详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/sensitive-data/result/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --database_name
    optional    string    query    数据库名称。
  --find_end_time
    optional    integer    query    敏感数据发现结束时间。
  --find_start_time
    optional    integer    query    敏感数据发现开始时间。
  --limit
    optional    integer    query    limit
  --marker
    optional    string    query    用于游标分页，表示查询ID大于该值的记录（不包含该ID），仅支持向前翻页，且不可与offset参数同时使用。
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序字段，FIND_TIME（仅使用limit、offset分页时有效）。
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数，且使用limit、offset分页时有效）。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecuritySensitiveDataDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "find_end_time": 1,
    "find_start_time": 1,
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true
  }
}
```

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    敏感数据发现详情总条数。
  content.[N].id
    integer    唯一标识，自动生成的ID。
  content.[N].cluster_name
    string    集群名称。
  content.[N].database_name
    string    数据库名。
  content.[N].schema_name
    string    模式名。
  content.[N].table_name
    string    表名称。
  content.[N].column_name
    string    字段名称。
  content.[N].rule_id
    string    规则id。
  content.[N].active_flag
    integer    是否有效。1:有效 2:无效 3:待确认。
  content.[N].classification_id
    string    数据密级id。
  content.[N].category_id
    string    分类ID。
  content.[N].sync_time
    integer    同步时间。
  content.[N].find_time
    integer    最后发现时间。
  content.[N].task_id
    string    任务id。
  page_info.next_marker
    string    返回下一页查询地址
  page_info.previous_marker
    string    返回前一页查询地址
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
    {
      "active_flag": 3,
      "category_id": "095bb855999f4d2e9750d36eed15c041",
      "cluster_name": "jdbc:postgresql://127.0.0.1:8000",
      "column_name": "name",
      "database_name": "dls1",
      "find_time": 1747983301098,
      "id": 1,
      "rule_id": "8a94800b966bb1df01966be0c4c70007",
      "schema_name": "dls",
      "sync_time": null,
      "table_name": "dws_table",
      "task_id": "bb5497e75e65413e950c4d90cb2ff62d"
    }
  ],
  "page_info": null,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.8222",
  "error_msg": "Invalid sorting parameter. Allowed parameters are:[find_time]"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
