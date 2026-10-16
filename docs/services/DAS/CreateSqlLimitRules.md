# CreateSqlLimitRules

添加SQL限流规则。目前仅支持MySQL和PostgreSQL数据库。
MySQL使用限制如下：
1.规则举例详细说明：例如关键字是"select~a", 含义为：select以及a为该并发控制所包含的两个关键字，~为关键字间隔符，即若执行SQL命令包含select与a两个关键字视为命中此条并发控制规则。
2.当SQL语句匹配多条限流规则时，优先生效最新添加的规则，之前的规则不再生效。
3.限流规则关键字有顺序要求，只会按顺序匹配。如：a~and~b 只会匹配 xxx a>1 and b>2，而不会匹配 xxx b>2 and a>1。
4.关键字可能大小写敏感，请执行 "show variables like 'rds_sqlfilter_case_sensitive'或者到实例参数设置页面进行确认。
5.部分版本只读实例不允许设置限流规则，如果要设置限流规则，请到主实例上进行添加。
6.系统表不限制、不涉及数据查询的不限制、root账号在特定版本下不限制。
PostgreSQL使用限制如下：
1.无法添加相同QUERY_ID或SQL语句的规则。
2.使用SQL语句添加规则时，需要确保存在数据库表，如：select * from test，需要确保数据库中有test表。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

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
    required    string    body    数据库类型
  --sql_limit_rules.[N].max_concurrency
    required    integer    body    最大并发数
  --sql_limit_rules.[N].pattern
    required    string    body    SQL限流规则。限流规则以~分隔关键字，例如select~a。规则举例详细说明：例如关键字是"select~a", 含义为：select以及a为该并发控制所包含的两个关键字，~为关键字间隔符，即若执行SQL命令包含select与a两个关键字视为命中此条并发控制规则。
  --sql_limit_rules.[N].sql_type
    required    string    body    SQL类型
  --database_name
    optional    string    body    数据库名（PostgreSQL必填）
  --sql_limit_rules.[N].his_sql_limit_switch
    optional    boolean    body    历史SQL限流开关。
    本开关仅对本条SQL限流规则生效。
    开启时，将kill掉命中此条SQL限流规则的已有会话。
  --sql_limit_rules.[N].max_waiting
    optional    integer    body    最大等待时间
```

## 请求示例

1. 执行 `hcloud DAS CreateSqlLimitRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateSqlLimitRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "datastore_type": "value",
    "sql_limit_rules": [
      {
        "his_sql_limit_switch": true,
        "max_concurrency": 1,
        "max_waiting": 1,
        "pattern": "value",
        "sql_type": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
