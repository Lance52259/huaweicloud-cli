# ListsAgencyPermissions

根据源库类型，目标库类型，是否自建，获取委托所需要的权限

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/agency/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --is_non_dbs
    required    boolean    query    是否自建。
  --source_type
    optional    string    query    源库类型
    - mysql
    - sqlserver
    - postgresql
    - hwsql
    - mongodb
    - dws
    - oracle
    - taurus
    - tauruslite
    - ddm
    - kafka
    - mrsKafka
    - gaussdb
    - gaussdbv5
    - gaussdbv5ha
    - gaussmongodb
    - cassandra
    - dmq
    - gaussdbt
    - gaussdb300
    - gaussdbtha
    - elasticsearch
    - db2
    - tidb
    - redis
    - rediscluster
    - gaussredis
    - mariadb
    - gaussdbv1
    - informix
    - dynamo
    - gausscassandra
    - oceanbase
  --target_type
    optional    string    query    目标库类型
    - mysql
    - sqlserver
    - postgresql
    - hwsql
    - mongodb
    - dws
    - oracle
    - taurus
    - tauruslite
    - ddm
    - kafka
    - mrsKafka
    - gaussdb
    - gaussdbv5
    - gaussdbv5ha
    - gaussmongodb
    - cassandra
    - dmq
    - gaussdbt
    - gaussdb300
    - gaussdbtha
    - elasticsearch
    - db2
    - tidb
    - redis
    - rediscluster
    - gaussredis
    - mariadb
    - gaussdbv1
    - informix
    - dynamo
    - gausscassandra
    - oceanbase
```

## 请求示例

1. 执行 `hcloud DRS ListsAgencyPermissions/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListsAgencyPermissions/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_non_dbs": true,
    "source_type": "value",
    "target_type": "value"
  }
}
```

```bash
hcloud DRS ListsAgencyPermissions/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  common_permissions.[N]
    array<string>    - DRS FullAccess 数据复制服务所有权限
  engine_permissions.[N]
    array<string>    -  GaussDB ReadOnlyAccess 云数据库 GaussDB服务的只读访问权限
    -  GeminiDB ReadOnlyAccess 分布式多模NoSQL数据库服务只读权限
    -  GaussDBforMSQLReadOnlyAccess 云数据库HUAWEIGaussDBforMSQL服务的只读访问权限
    -  DWS ReadOnlyAccess 数据仓库服务只读权限
    -  DDM ReadOnlyAccess 分布式数据库中间件服务只读权限
    -  DDS ReadOnlyPolicy 文档数据库服务资源只读权限
    -  RDS ReadOnlyAccess 关系型数据库服务资源只读权限
    -  MRS ReadOnlyAccess MapReduce服务只读权限,包括集群查询操作,基础服务弹性云服务器、裸金属服务器、云硬盘、虚拟私有云只读权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\"common_permissions\": [\n    \"DRS FullAccess\",\n  ],\n  \"engine_permissions\": [\n    \"RDS ReadOnlyAccess\",\n    \"GaussDBforMSQLReadOnlyAccess\"\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
