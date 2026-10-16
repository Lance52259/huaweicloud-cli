# ShowSqlDetail

获取指定SQL语句的详细信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/{{instance_id}}/sqls/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：
     SQL语句ID。可在SQL列表查询接口ID字段获取。
    **约束限制**：
    不涉及
    **取值范围**：
    以SQL列表查询接口获取值为准。
    **默认取值**：
    不涉及
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud DBSS ShowSqlDetail --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql.audit_result
    string    审计结果
  sql.client_port
    integer    客户端端口
  sql.client_ip
    string    客户端IP
  sql.client_mac
    string    客户端MAC地址
  sql.client_name
    string    客户端名称
  sql.client_os_name
    string    客户端系统主机名称
  sql.client_os_user
    string    客户端操作系统用户名
  sql.client_port_str
    string    客户端端口字符
  sql.client_tool
    string    客户端连接工具
  sql.db_port
    integer    数据库端口
  sql.db_instance
    string    数据库实例
  sql.db_ip
    string    数据库IP
  sql.db_mac
    string    数据库MAC地址
  sql.db_port_str
    string    数据库端口字符
  sql.db_service_name
    string    数据库服务名称
  sql.db_session_id
    string    数据库连接ID
  sql.db_type
    string    数据库类型
    - MYSQL：MySQL
    - ORACLE：Oracle
    - POSTGRESQL：PostgreSQL
    - SQLSERVER：SQL Server
    - DAMENG：DAMENG
    - TAURUS：Taurus DB
    - DWS：GaussDB(DWS)
    - KINGBASE：Kingbase
    - GAUSSDBOPENGAUSS：GaussDB/openGauss
    - GREENPLUM：Greenplum
    - HIGHGO：HIGHGO
    - SHENTONG：ShenTong
    - GBASE8A：GBase 8a
    - GBASE8S：GBase 8s
    - GBASEXDM：GBase XDM
    - MONGODB：MongoDB
    - DDS：DDS(MongoDB)
  sql.db_user
    string    数据库用户
  sql.end_time
    string    请求结束时间
  sql.execute_time
    integer    执行时长
  sql.field
    string    操作对象类型信息
  sql.id
    string    记录ID
  sql.level
    string    风险等级  
    - LOW：低 
    - MEDIUM：中 
    - HIGH：高 
    - NO_RISK：无
  sql.lines
    string    影响行数
  sql.log_result
    string    登入登出结果
  sql.object
    string    操作对象
  sql.object_type
    string    操作对象类型
  sql.query_id
    string    查询ID
  sql.query_type
    string    操作类型
  sql.response_length
    integer    数据长度
  sql.response_status
    string    响应状态
  sql.rule_id
    string    规则ID
  sql.rule_name
    string    规则名称
  sql.rule_type
    string    规则类型
  sql.schema
    string    数据库SCHEMA
  sql.scope_id
    string    审计范围ID
  sql.scope_name
    string    审计范围名称
  sql.sql_response
    string    SQL返回结果
  sql.sql_result
    string    SQL处理结果
  sql.sql_statement
    string    SQL语句内容
  sql.start_time
    string    请求开始时间
  sql.tcp_session_id
    string    TCP连接ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql": {
    "audit_result": "SUCCESS",
    "client_ip": "100.79.0.247",
    "client_mac": "",
    "client_name": "",
    "client_os_name": "",
    "client_os_user": "",
    "client_port": 0,
    "client_port_str": "--",
    "client_tool": "",
    "db_instance": "",
    "db_ip": "10.0.0.37",
    "db_mac": "",
    "db_port": 3306,
    "db_port_str": "3306",
    "db_service_name": "",
    "db_session_id": "10374",
    "db_type": "MySQL5.7.44-241205",
    "db_user": "root",
    "end_time": "2025-08-07 06:57:43",
    "execute_time": 0,
    "field": null,
    "id": "J8Zcg5gBPj4d6CRtK3Y4",
    "level": "",
    "lines": "1",
    "log_result": "",
    "object": null,
    "object_type": "VARIABLE",
    "query_id": "16d3aeff-c11c-4d22-8e60-d943b9f55dc5",
    "query_type": "SELECT",
    "response_length": 0,
    "response_status": "EXECUT_SUCCESS",
    "rule_id": "",
    "rule_name": "",
    "rule_type": "",
    "schema": "",
    "scope_id": "tcg7LJgBTpKZyZbbeDjk",
    "scope_name": "FULL_AUDIT_RULES",
    "sql_response": null,
    "sql_result": "SUCCESS",
    "sql_statement": "SELECT @@session.transaction_isolation",
    "start_time": "2025-08-07 06:57:43",
    "tcp_session_id": "10374"
  }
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
### 错误响应示例（HTTP 401）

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
