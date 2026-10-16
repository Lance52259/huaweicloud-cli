# ShowDasRecommendSqlLimitRule

根据条件（包括模板所代表的sql平均时长，条数，最大执行时长，前三者混合）自动推荐SQL限流规则

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/das-recommend-sql-limit-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例id
  --engine_type
    required    string    body    引擎类型，目前只支持mysql或者taurus
  --recommend_count
    required    integer    body    推荐数量
  --node_id
    optional    string    body    如果选择了taurus， 那么需要制定node id
  --rds_recommendation_type
    optional    string    body    如果是rds类型， 那么可以选择'count', 'average_time', 'max_time', 'all'这几种类型
  --taurus_recommendation_type
    optional    string    body    如果选择了taurus类型，那么可以选择'count', 'avg_time'
```

## 请求示例

1. 执行 `hcloud DAS ShowDasRecommendSqlLimitRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowDasRecommendSqlLimitRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "node_id": "value",
    "rds_recommendation_type": "value",
    "recommend_count": 1,
    "taurus_recommendation_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowDasRecommendSqlLimitRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例id
  sql_limit_infos.[N].raw_sql.session_id
    number    会话id
  sql_limit_infos.[N].raw_sql.host
    string    主机ip
  sql_limit_infos.[N].raw_sql.sql
    string    sql
  sql_limit_infos.[N].raw_sql.db
    string    数据库名称
  sql_limit_infos.[N].raw_sql.user
    string    会话用户名
  sql_limit_infos.[N].raw_sql.sql_type
    string    SQL类型
  sql_limit_infos.[N].raw_sql.time
    integer    时间
  sql_limit_infos.[N].average_time
    number    平均时间
  sql_limit_infos.[N].keyword
    string    限流关键字
  sql_limit_infos.[N].recommend_type
    string    推荐类型
  sql_limit_infos.[N].count
    number    数量
  sql_limit_infos.[N].max_time
    integer    mysql 提供， taurus不提供
  sql_limit_infos.[N].exe_time
    integer    执行时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "string",
  "sql_limit_infos": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
