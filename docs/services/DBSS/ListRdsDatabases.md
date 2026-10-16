# ListRdsDatabases

查询RDS数据库列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/databases/rds`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --db_type
    required    string    query    **参数解释**：
    数据库类型
    **约束限制**：
    区分大小写，只能传递取值范围内的值
    **取值范围**：
      - MYSQL: Mysql
      - ORACLE: Oracle
      - POSTGRESQL: PostgreSQL
      - SQLSERVER: SQL Server
      - DAMENG: DAMENG
      - TAURUS: TaurusDB
      - DWS: GaussDB DWS
      - KINGBASE: KINGBASE
      - MARIADB: MariaDB
      - GAUSSDBOPENGAUSS: GaussDB/openGauss
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于100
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
```

## 请求示例

```bash
hcloud DBSS ListRdsDatabases --cli-profile=profileName --project_id=value --db_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].id
    string    ID
  databases.[N].db_name
    string    数据库名称
  databases.[N].status
    string    实例状态。
    - BUILD：表示实例正在创建。
    - ACTIVE：表示实例正常。
    - FAILED：表示实例异常。
    - FROZEN：表示实例冻结。
    - MODIFYING：表示实例正在扩容。
    - REBOOTING：表示实例正在重启。
    - RESTORING：表示实例正在恢复。
    - MODIFYING INSTANCE TYPE：表示实例正在转主备。
    - SWITCHOVER：表示实例正在主备切换。
    - MIGRATING：表示实例正在迁移。
    - BACKING UP：表示实例正在进行备份。
    - MODIFYING DATABASE PORT：表示实例正在修改数据库端口。
    - STORAGE FULL：表示实例磁盘空间满。
  databases.[N].port
    string    数据库端口
  databases.[N].ip
    string    数据库IP
  databases.[N].instance_name
    string    rds实例名称
  databases.[N].type
    string    数据库类型
    - MYSQL：MySql
    - ORACLE：Oracle
    - POSTGRESQL：PostgreSQL
    - SQLSERVER：SQL Server
    - DAMENG：DAMENG
    - TAURUS：TaurusDB
    - DWS：GaussDB DWS
    - KINGBASE：KINGBASE
    - MARIADB：MariaDB
    - GAUSSDBOPENGAUSS：GaussDB/openGauss
  databases.[N].version
    string    版本
  databases.[N].is_supported
    boolean    是否支持免agent审计
  databases.[N].enterprise_id
    string    企业项目ID
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "db_name": "rds-cwx1216198",
      "enterprise_id": "0",
      "id": "5a5c4ca8b10f4b00bc88e03866fe3fd4in01",
      "instance_name": "rds-cwx1216198",
      "ip": "192.168.0.159",
      "is_supported": null,
      "port": "3306",
      "status": "ACTIVE",
      "type": "MySQL",
      "version": "5.7"
    },
    {
      "db_name": "rds-5c25",
      "enterprise_id": "0",
      "id": "3f1cfaac552e42f1bb9855993586076cin01",
      "instance_name": "rds-5c25",
      "ip": "192.168.0.14",
      "is_supported": null,
      "port": "3306",
      "status": "FROZEN",
      "type": "MySQL",
      "version": "5.7"
    }
  ],
  "total_count": 2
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
