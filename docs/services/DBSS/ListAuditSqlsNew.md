# ListAuditSqlsNew

查询审计SQL语句

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/sqls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --page
    required    integer    body    页码
  --size
    required    integer    body    条数
  --time_order
    required    string    body    时间顺序
    - DESC：降序
    - ASC：升序
  --client_ip
    optional    string    body    客户端IP
  --client_name
    optional    string    body    客户端名称
  --db_ip
    optional    string    body    数据库IP
  --db_user
    optional    string    body    数据库用户
  --query_type
    optional    string    body    查询类型
    - LOGIN：LOGIN
    - CREATE_TABLE：CREATE TABLE
    - CREATE_TABLESPACE：CREATE TABLESPACE
    - DROP_TABLE：DROP TABLE
    - DROP_TABLESPACE：DROP TABLESPACE
    - DELETE：DELETE
    - INSERT：INSERT
    - INSERT_SELECT：INSERT SELECT
    - SELECT：SELECT
    - SELECT_FOR_UPDATE：SELECT FOR UPDATE
    - UPDATE：UPDATE
    - CREATE_USER：CREATE USER
    - DROP_USER：DROP USER
    - GRANT：GRANT
    - OPERATE：OPERATE
    - ALL: ALL
  --risk_levels
    optional    string    body    风险级别
    - HIGH：高
    - MEDIUM：中
    - LOW：低
    - NO_RISK：无
  --rule_name
    optional    string    body    规则名称
  --sql_response
    optional    string    body    响应结果
    - SUCCESS：成功
    - FAILED：失败
  --sql_statement
    optional    string    body    sql语句
  --time.end_time
    optional    string    body    结束时间，必须和start_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.start_time
    optional    string    body    开始时间，必须和end_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.time_range
    optional    string    body    时间范围。和start_time，end_time不能同时使用，同时传该参数优先级更高。
    - HALF_HOUR：半小时
    - HOUR：1小时
    - THREE_HOUR：3小时
    - TWELVE_HOUR：12小时
    - DAY：1天
    - WEEK：一周
    - MONTH：一个月
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditSqlsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditSqlsNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_ip": "value",
    "client_name": "value",
    "db_ip": "value",
    "db_user": "value",
    "page": 1,
    "query_type": "value",
    "risk_levels": "value",
    "rule_name": "value",
    "size": 1,
    "sql_response": "value",
    "sql_statement": "value",
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    },
    "time_order": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ListAuditSqlsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  count
    integer    总数
  sqls.[N].sql.id
    string    ID
  sqls.[N].sql.sql_statement
    string    sql语句
  sqls.[N].sql.client_ip
    string    客户端IP
  sqls.[N].sql.client_name
    string    客户端名称
  sqls.[N].sql.db_ip
    string    数据库IP
  sqls.[N].sql.db_user
    string    数据库用户名
  sqls.[N].sql.query_type
    string    查询类型
    - LOGIN：LOGIN
    - CREATE_TABLE：CREATE TABLE
    - CREATE_TABLESPACE：CREATE TABLESPACE
    - DROP_TABLE：DROP TABLE
    - DROP_TABLESPACE：DROP TABLESPACE
    - DELETE：DELETE
    - INSERT：INSERT
    - INSERT_SELECT：INSERT SELECT
    - SELECT：SELECT
    - SELECT_FOR_UPDATE：SELECT FOR UPDATE
    - UPDATE：UPDATE
    - CREATE_USER：CREATE USER
    - DROP_USER：DROP USER
    - GRANT：GRANT
    - OPERATE：OPERATE
    - ALL：ALL
  sqls.[N].sql.operated_obj_info.[N].column_name
    string    列名
  sqls.[N].sql.operated_obj_info.[N].object_type
    string    操作对象类型
    - VARIABLE：变量
    - ""：空
  sqls.[N].sql.operated_obj_info.[N].schema_name
    string    schema名称
  sqls.[N].sql.operated_obj_info.[N].sql_type
    string    sql类型
    - LOGIN：LOGIN
    - CREATE_TABLE：CREATE TABLE
    - CREATE_TABLESPACE：CREATE TABLESPACE
    - DROP_TABLE：DROP TABLE
    - DROP_TABLESPACE：DROP TABLESPACE
    - DELETE：DELETE
    - INSERT：INSERT
    - INSERT_SELECT：INSERT SELECT
    - SELECT：SELECT
    - SELECT_FOR_UPDATE：SELECT FOR UPDATE
    - UPDATE：UPDATE
    - CREATE_USER：CREATE USER
    - DROP_USER：DROP USER
    - GRANT：GRANT
    - OPERATE：OPERATE
    - ALL：ALL
  sqls.[N].sql.operated_obj_info.[N].sys_name
    string    系统名称
  sqls.[N].sql.operated_obj_info.[N].table_name
    string    表名
  sqls.[N].sql.rule_name
    string    规则名称
  sqls.[N].sql.risk_level
    string    风险级别
    - HIGH：高
    - MEDIUM：中
    - LOW：低
    - NO_RISK：无风险
  sqls.[N].sql.start_time
    string    审计开始时间
  sqls.[N].sql.sql_response
    string    响应结果
    - SUCCESS：成功
    - FAILED：失败
  sqls.[N].sql.db_instance
    string    数据库实例
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "sqls": [
    {
      "sql": {
        "client_ip": "fe80::f816:3eff:feca:22f5",
        "client_name": "",
        "db_instance": "",
        "db_ip": "fe80::f816:3eff:feca:22f5",
        "db_user": "root",
        "id": "o1n8BI8BDdIO3rwS4Rea",
        "operated_obj_info": [
          {
            "column_name": "",
            "object_type": "TABLE",
            "schema_name": "test",
            "sql_type": "CREATE TABLE",
            "sys_name": "",
            "table_name": "test"
          },
          {
            "column_name": "",
            "object_type": "TABLE",
            "schema_name": "test",
            "sql_type": "CREATE",
            "sys_name": "",
            "table_name": "test"
          }
        ],
        "query_type": "CREATE TABLE",
        "risk_level": "",
        "rule_name": "全审计规则",
        "sql_response": "SUCCESS",
        "sql_statement": "create table test(name varchar(1000), age int)",
        "start_time": "2024-04-22 08:46:02"
      }
    },
    {
      "sql": {
        "client_ip": "fe80::f816:3eff:feca:22f5",
        "client_name": "",
        "db_instance": "",
        "db_ip": "fe80::f816:3eff:feca:22f5",
        "db_user": "root",
        "id": "pFn8BI8BDdIO3rwS4Rea",
        "operated_obj_info": [
          {
            "column_name": "",
            "object_type": "",
            "schema_name": "test",
            "sql_type": "CREATE",
            "sys_name": "",
            "table_name": ""
          }
        ],
        "query_type": "CREATE",
        "risk_level": "",
        "rule_name": "全审计规则",
        "sql_response": "FAILED",
        "sql_statement": "create table test",
        "start_time": "2024-04-22 08:46:02"
      }
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
