# ShowDatabase

查询指定逻辑库的详细信息。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/databases/{{ddm_dbname}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ddm_dbname
    required    string    path    需要查询的逻辑库名称，不区分大小写。
  --instance_id
    required    string    path    DDM实例ID
```

## 请求示例

```bash
hcloud DDM ShowDatabase --cli-profile=profileName --project_id=value --ddm_dbname=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  database.name
    string    逻辑库名称。
  database.created
    integer    逻辑库的创建时间。
  database.status
    string    状态。
  database.updated
    integer    DDM实例最后更新时间。
  database.databases.[N].dbslot
    integer    分片数。
  database.databases.[N].name
    string    分片名称。
  database.databases.[N].status
    string    状态。
  database.databases.[N].created
    integer    创建时间。
  database.databases.[N].updated
    integer    最近更新时间。
  database.databases.[N].id
    string    所在RDS的id。
  database.databases.[N].idName
    string    所在RDS的名称。
  database.shard_mode
    string    逻辑库的工作模式。
    
    - cluster表示逻辑库是拆分模式。
    - single表示逻辑库是非拆分模式。
  database.shard_number
    integer    同一种工作模式下逻辑库分片的数量。
  database.shard_unit
    integer    单个RDS上的逻辑库分片数。
  database.dataVips.[N]
    array<string>    连接逻辑库使用的IP:端口。
  database.used_rds.[N].id
    string    关联RDS节点ID。
  database.used_rds.[N].name
    string    关联RDS名称
  database.used_rds.[N].status
    string    关联RDS状态。
  database.used_rds.[N].error_msg
    string    响应信息，若无异常信息则不返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database": {
    "created": 1604631243234,
    "dataVips": [
      {
        "id": "192.168.185.97:5066"
      }
    ],
    "databases": [
      {
        "created": 1604631243234,
        "dbslot": 0,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0000",
        "name": "db_7567_0000",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 1,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0001",
        "name": "db_7567_0001",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 2,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0002",
        "name": "db_7567_0002",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 3,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0003",
        "name": "db_7567_0003",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 4,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0004",
        "name": "db_7567_0004",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 5,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0005",
        "name": "db_7567_0005",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 6,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0006",
        "name": "db_7567_0006",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 7,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0007",
        "name": "db_7567_0007",
        "status": "RUNNING",
        "updated": 1604631243234
      }
    ],
    "name": "db_7567",
    "shard_mode": "cluster",
    "shard_number": 8,
    "shard_unit": 8,
    "status": "RUNNING",
    "updated": 1604631243234,
    "used_rds": [
      {
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "name": "rds-5338",
        "status": "normal"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
