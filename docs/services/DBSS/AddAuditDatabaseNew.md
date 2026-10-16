# AddAuditDatabaseNew

添加自建数据库

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/databases`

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
  --database.charset
    required    string    body    字符集。
    - GBK：GBK
    - UTF8：UTF8
  --database.db_classification
    required    string    body    数据库分类
    - RDS：RDS数据库
    - ECS：自建数据库
  --database.ip
    required    string    body    数据库IP
  --database.name
    required    string    body    数据库名称
  --database.os
    required    string    body    数据库操作系统
    - LINUX64：LINUX64
    - WINDOWS64：WINDOWS64
    - UNIX：UNIX
  --database.port
    required    string    body    数据库端口
  --database.type
    required    string    body    数据库类型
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
  --database.version
    required    string    body    数据库版本
  --database.instance_name
    optional    string    body    数据库实例名称
```

## 请求示例

1. 执行 `hcloud DBSS AddAuditDatabaseNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS AddAuditDatabaseNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": {
      "charset": "value",
      "db_classification": "value",
      "instance_name": "value",
      "ip": "value",
      "name": "value",
      "os": "value",
      "port": "value",
      "type": "value",
      "version": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS AddAuditDatabaseNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    数据库ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "Fadq-Y4B51p4J06sRc4F"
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
