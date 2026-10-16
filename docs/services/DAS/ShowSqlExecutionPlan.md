# ShowSqlExecutionPlan

查询SQL执行计划。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql/explain`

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
  --database
    required    string    query    数据库名称
  --db_user_id
    required    string    query    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
  --sql
    required    string    query    SQL语句
```

## 请求示例

1. 执行 `hcloud DAS ShowSqlExecutionPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSqlExecutionPlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database": "value",
    "db_user_id": "value",
    "sql": "value"
  }
}
```

```bash
hcloud DAS ShowSqlExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_plans.[N].id
    string    id
  execution_plans.[N].select_type
    string    select子句的类型
  execution_plans.[N].table
    string    数据库表
  execution_plans.[N].partitions
    string    查询将匹配记录的分区
  execution_plans.[N].type
    string    访问类型
  execution_plans.[N].possible_keys
    string    可能使用的键(索引)
  execution_plans.[N].key
    string    实际使用的键(索引)
  execution_plans.[N].key_len
    string    决定使用的键的长度
  execution_plans.[N].ref
    string    使用哪个列或常数与键一起来选择行
  execution_plans.[N].rows
    string    MySQL认为它执行查询时必须检查的行数
  execution_plans.[N].filtered
    string    按表条件过滤的表行的估计百分比
  execution_plans.[N].extra
    string    其他信息
  error_message
    string    SQL执行失败时，显示执行错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_plans": [
    {
      "extra": "No tables used",
      "filtered": "",
      "id": "1",
      "key": "",
      "key_len": "",
      "partitions": "",
      "possible_keys": "",
      "ref": "",
      "rows": "",
      "select_type": "SIMPLE",
      "table": "",
      "type": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
