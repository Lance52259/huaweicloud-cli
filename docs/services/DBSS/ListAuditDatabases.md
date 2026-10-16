# ListAuditDatabases

查询数据库列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/{{instance_id}}/dbss/audit/databases`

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
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于10000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
  --status
    optional    string    query    实例状态
    - ON :开启
    - OFF : 关闭
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditDatabases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "status": "value"
  }
}
```

```bash
hcloud DBSS ListAuditDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].database.id
    string    数据库ID
  databases.[N].database.name
    string    数据库名称
  databases.[N].database.type
    string    添加的数据库类型：
    - MYSQL：MySQL
    - ORACLE：Oracle
    - POSTGRESQL：PostgreSQL
    - SQLSERVER：SqlServer
    - DAMENG：Dameng
    - TAURUS：Taurus
    - DWS：Dws
    - KINGBASE：Kingbase
    - GAUSSDBOPENGAUSS：GaussDB(for openGauss)
    - GREENPLUM：Greenplum
    - HIGHGO：HighGo
    - SHENTONG：ShenTong
    - GBASE8A：GBase 8a
    - GBASE8S：GBase 8s
    - GBASEXDM：GBase XDM
    - MONGODB：MongoDB
    - DDS：DDS（Document Database Service）
  databases.[N].database.version
    string    数据库版本
  databases.[N].database.charset
    string    数据库字符集
    - GBK：GBK
    - UTF8：UTF8
  databases.[N].database.ip
    string    数据库IP
  databases.[N].database.port
    string    数据库端口
  databases.[N].database.os
    string    数据库操作系统
  databases.[N].database.status
    string    实例状态
    - ON：开启
    - OFF： 关闭
  databases.[N].database.instance_name
    string    数据库实例名
  databases.[N].database.audit_status
    string    数据库的运行状态
    - ACTIVE：运行中
    - SHUTOFF：已关闭
    - ERROR：故障
  databases.[N].database.agent_url.[N]
    array<string>    agent的唯一ID
  databases.[N].database.db_classification
    string    数据库分类
    - RDS：表示RDS数据库
    - ECS：自建数据库
  databases.[N].database.rds_audit_switch_mismatch
    boolean    rds实例审计开关状态不匹配。当数据库审计开启且rds侧日志上传开关关闭时该字段为true。
  databases.[N].database.rds_id
    string    RDS数据库的ID。
  databases.[N].database.rds_obj_info
    string    RDS数据库信息。
  databases.[N].database.dws_obj_info
    string    DWS数据库信息。
  databases.[N].database.clouddb_obj_info
    string    云数据库信息，该字段已废弃。
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "database": {
        "agent_url": [
          "zrKw83gBCwCqSg3Bkt1P"
        ],
        "audit_status": null,
        "charset": "UTF8",
        "db_classification": "ECS",
        "id": "zLKv83gBCwCqSg3BJt0m",
        "instance_name": "",
        "ip": "192.168.0.204",
        "name": "db01",
        "os": "LINUX64",
        "port": "3306",
        "status": "OFF",
        "type": "MYSQL",
        "version": "5.0"
      }
    }
  ]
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
