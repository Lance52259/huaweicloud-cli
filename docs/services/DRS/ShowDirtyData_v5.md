# ShowDirtyData

查询异常数据列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/dirty-data`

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
  --anonymize_mode
    optional    boolean    query    是否脱敏。
  --begin_time
    optional    string    query    开始时间，UTC时间，例如：2020-09-01T18:50:20Z
  --end_time
    optional    string    query    结束时间，UTC时间，例如：2020-09-01T19:50:20Z
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
  --task_mode
    optional    string    query    查询任务阶段信息，不传默认查增量阶段信息。
    - FULL_TRANSFER，全量阶段
```

## 请求示例

1. 执行 `hcloud DRS ShowDirtyData/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowDirtyData/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "anonymize_mode": true,
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "task_mode": "value"
  }
}
```

```bash
hcloud DRS ShowDirtyData/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  dirty_data_list.[N].db_name
    string    数据库名称。
  dirty_data_list.[N].schema_name
    string    模式名称。
  dirty_data_list.[N].table_name
    string    表名称。
  dirty_data_list.[N].error_sql
    string    异常SQL。
  dirty_data_list.[N].error_time
    string    发生异常时间，UTC时间，例如：2023-06-10T03:01:52Z
  dirty_data_list.[N].error_msg
    string    异常信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "dirty_data": [
    {
      "db_name": "gltest01",
      "error_msg": "ERROR: null value in column \"c2\" violates not-null constraint",
      "error_sql": "INSERT INTO \"gltest\".\"decimal_01\" (\"c1\",\"c2\",\"c3\") VALUES (2,NULL,'2.000000000000000000000000000'::numeric)",
      "error_time": "2020-09-01T18:50:20.200Z",
      "schema_name": "gltest",
      "table_name": "decimal_01"
    }
  ]
}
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
