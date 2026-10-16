# ListObejectLevelCompareDetail

查询对象对比任务详情。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/object/compare/{{compare_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --compare_type
    required    string    path    对象类型：
    - DB：数据库。
    - TABLE：表。
    - VIEW：视图。
    - EVENT：事件。
    - ROUTINE：存储过程和函数。
    - INDEX：索引。
    - TRIGGER：触发器。
    - SYNONYM：同义词。
    - FUNCTION：函数。
    - PROCEDURE：存储过程。
    - TYPE：自定义类型。
    - RULE：规则。
    - DEFAULT_TYPE：缺省值。
    - PLAN_GUIDE：执行计划。
    - CONSTRAINT：约束。
    - FILE_GROUP：文件组。
    - PARTITION_FUNCTION：分区函数。
    - PARTITION_SCHEME：分区方案。
    - TABLE_COLLATION：表的排序规则。
  --job_id
    required    string    path    任务ID。
  --compare_job_id
    optional    string    query    对比任务ID，不填写时默认返回最新的对比任务信息。
  --limit
    optional    integer    query    每页显示的条目数量，最大值1000。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. 执行 `hcloud DRS ListObejectLevelCompareDetail/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListObejectLevelCompareDetail/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "compare_type": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "compare_job_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ListObejectLevelCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    对比数量。
  compare_detail.[N].source_db_name
    string    源库名称。
  compare_detail.[N].target_db_name
    string    目标库名称。
  compare_detail.[N].source_db_value
    string    在源库的值。
  compare_detail.[N].target_db_value
    string    在目标库的值。
  compare_detail.[N].status
    integer    对比结果，0为不一致，2为一致，3为未完成。
  compare_detail.[N].error_message
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_detail": [
    {
      "source_db_name": "db1",
      "source_db_value": "tb1",
      "status": 2,
      "target_db_name": "db1",
      "target_db_value": "tb1"
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
