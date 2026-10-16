# ListConfigurationTemplates

获取参数模板列表，包括所有数据库的默认参数模板和用户创建的参数模板。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_name
    optional    string    query    【参数解释】
    数据库名称。
    【约束限制】
    不限制。
    【取值范围】
    cassandra：表示支持GeminiDB Cassandra实例。
    redis：表示支持GeminiDB Redis实例。
    influxdb：表示支持GeminiDB Influx实例。
    mongodb： 表示支持GeminiDB Mongo实例。
    【默认取值】
    不传该参数，则表示查询所有数据库类型。
  --limit
    optional    integer    query    查询个数上限值。
    - 取值范围: 1~100。
    - 不传该参数时，默认查询前100条信息。
  --mode
    optional    string    query    【参数解释】
    数据库实例类型。
    【约束限制】
    不限制。
    【取值范围】
    * 取值为“CloudNativeCluster”, 表示查询支持GeminiDB Cassandra云原生部署模式实例的参数模板。
    * 取值为“Cluster”, 表示查询GeminiDB Cassandra经典部署模式实例、GeminiDB Influx经典部署模式实例、GeminiDB Redis Proxy集群经典部署模式实例支持的参数模板。
    * 取值为“Replication”, 表示查询支持GeminiDB Redis经典部署模式主备类型实例的参数组。
    * 取值为“InfluxdbSingle”, 表示查询支持GeminiDB Influx经典部署模式单节点类型实例的参数组。
    * 取值为“ReplicaSet”, 表示查询支持GeminiDB Mongo副本集类型实例的参数组。
    * 取值为“All”， 表示查询所有部署模式的参数模板。
    【默认取值】
    不传该参数，则表示查询经典部署模式实例支持的参数组。
  --offset
    optional    integer    query    索引位置，偏移量。
      - 从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
      - 取值必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListConfigurationTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListConfigurationTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_name": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ListConfigurationTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数。
  quota
    integer    用户可创建的自定义参数模板最大数量。
  configurations.[N].id
    string    参数模板ID。
  configurations.[N].name
    string    参数模板名称。
  configurations.[N].description
    string    参数模板描述。
  configurations.[N].datastore_version_name
    string    数据库版本名称。
  configurations.[N].datastore_name
    string    数据库名称。
    【取值范围】
    cassandra：表示支持GeminiDB Cassandra实例。
    redis：表示支持GeminiDB Redis实例。
    influxdb：表示支持GeminiDB Influx实例。
    mongodb： 表示支持GeminiDB Mongo实例。
  configurations.[N].created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800
  configurations.[N].updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configurations.[N].mode
    string    数据库实例类型。
    GeminiDB Cassandra经典部署模式集群类型为"Cluster"。
    GeminiDB Cassandra云原生部署模式集群类型为"CloudNativeCluster"。
    GeminiDB Mongo副本集类型为"ReplicaSet"。
    GeminiDB Mongo集群类型为"Sharding"。
    GeminiDB Influx经典部署模式集群类型为"Cluster"。
    GeminiDB Influx经典部署模式单节点类型为"InfluxdbSingle"。
    GeminiDB Redis经典部署模式集群类型为“Cluster”。
  configurations.[N].user_defined
    boolean    是否是用户自定义参数模板：
    - false，表示为系统默认参数模板。
    - true，表示为用户自定义参数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr06",
      "mode": "Cluster",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "Default parameter group for cassandra 3.11",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr06",
      "mode": "Cluster",
      "name": "Default-Cassandra-3.11",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 2,
  "quota": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
