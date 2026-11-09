# AddAuditDatabaseNew

添加自建数据库

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS AddAuditDatabaseNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS AddAuditDatabaseNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database": {
      "charset": "UTF8",
      "db_classification": "ECS,ECS",
      "instance_name": "testaaa",
      "ip": "1.1.1.1",
      "name": "test",
      "os": "LINUX64,WINDOWS64,UNIX",
      "port": 66,
      "type": "POSTGRESQL",
      "version": 7.4
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS AddAuditDatabaseNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
