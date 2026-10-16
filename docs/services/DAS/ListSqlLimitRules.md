# ListSqlLimitRules

查询SQL限流规则。目前仅支持MySQL和PostgreSQL数据库。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    query    数据库类型
  --database_name
    optional    string    query    数据库名（PostgreSQL必填）
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListSqlLimitRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSqlLimitRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "datastore_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_limit_rules.[N].id
    string    SQL限流规则ID
  sql_limit_rules.[N].sql_type
    string    SQL类型
  sql_limit_rules.[N].pattern
    string    限流规则
  sql_limit_rules.[N].max_concurrency
    integer    最大并发数
  sql_limit_rules.[N].max_waiting
    integer    最大等待时间
  total_count
    integer    SQL限流规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_limit_rules": [
    {
      "id": "6",
      "max_concurrency": 1,
      "pattern": "select~var~where~id",
      "sql_type": "SELECT"
    },
    {
      "id": "7",
      "max_concurrency": 10,
      "pattern": "update~table01~where~id",
      "sql_type": "UPDATE"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
