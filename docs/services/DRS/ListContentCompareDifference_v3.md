# ListContentCompareDifference

查询内容对比差异。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/content-difference`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --compare_job_id
    required    string    path    对比任务ID。
  --job_id
    required    string    path    任务ID。
  --db_name
    optional    string    query    源库名称。
  --limit
    optional    integer    query    每页显示的条目数量，最大值1000。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
  --table_name
    optional    string    query    表名。
```

## 请求示例

1. 执行 `hcloud DRS ListContentCompareDifference/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListContentCompareDifference/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "compare_job_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "table_name": "value"
  }
}
```

```bash
hcloud DRS ListContentCompareDifference/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数量。
  target_meta_is_null
    integer    对比不一致详情数量：只有源库存在。
  source_meta_is_null
    integer    对比不一致详情数量：只有目标库存在。
  source_target_meta_not_null
    integer    对比不一致详情数量：源和目标端均存在。
  contents_infos.[N].source_key_value.[N]
    array<string>    源库KEY值列表。
  contents_infos.[N].target_key_value.[N]
    array<string>    目标库KEY值列表。
  contents_infos.[N].select_sql
    string    查询源库的SQL。
  contents_infos.[N].target_select_sql
    string    查询目标库的SQL。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "contents_infos": [
    {
      "select_sql": "select * from db1.tb1 where id=5",
      "source_key_value": [
        "id=5"
      ],
      "target_key_value": [
        "id=5"
      ],
      "target_select_sql": "select * from db1.tb1 where id=5"
    }
  ],
  "count": 1,
  "source_meta_is_null": 0,
  "source_target_meta_not_null": 1,
  "target_meta_is_null": 0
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
