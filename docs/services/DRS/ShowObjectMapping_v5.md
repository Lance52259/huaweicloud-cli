# ShowObjectMapping

查询实时同步映射关系包括对象选择时的库映射、schema映射、表映射和数据加工时的列映射。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/object-mappings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --db_name
    optional    string    body    库名。
  --has_column_info
    optional    boolean    body    是否有映射。
  --limit
    optional    integer    body    每页显示的条目数量。默认为10，取值范围【1-1000】
  --offset
    optional    integer    body    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
  --schema_name
    optional    string    body    模式名。
  --table_name
    optional    string    body    表名。
```

## 请求示例

1. 执行 `hcloud DRS ShowObjectMapping/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowObjectMapping/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_name": "value",
    "has_column_info": true,
    "limit": 1,
    "offset": 1,
    "schema_name": "value",
    "table_name": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ShowObjectMapping/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  object_mapping_list.[N].object_name
    string    对象名
  object_mapping_list.[N].source_db_name
    string    源数据库库名。
  object_mapping_list.[N].source_schema_name
    string    源数据库模式名。
  object_mapping_list.[N].source_table_name
    string    源数据库表名。
  object_mapping_list.[N].target_db_name
    string    目标数据库库名。
  object_mapping_list.[N].target_schema_name
    string    目标数据库模式名。
  object_mapping_list.[N].target_table_name
    string    目标数据库表名。
  object_mapping_list.[N].has_column_info
    boolean    是否有列映射。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"object_mapping_list\": [\n    {\n      \"object_name\":\"yf-*-*-aaaa\"\n      \"source_db_name\": \"yf\",\n      \"source_table_name\": \"aaaa\",\n      \"target_db_name\": \"yf\",\n      \"target_table_name\": \"aaaa\"\n    }\n  ],\n  \"count\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
