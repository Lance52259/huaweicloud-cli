# CreateConfiguration

创建参数模板。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释：**
    参数模板名称。
    **约束限制：**
    最长64个字符，只允许大写字母、小写字母、数字、和“-_.”特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --datastore.mode
    optional    string    body    **参数解释：**
    数据库实例类型。
    **约束限制：**
    当创建支持GeminiDB Mongo、GeminiDB Cassandra云原生部署模式实例的参数模板， 该参数必选。
    **取值范围：**
    - GeminiDB Mongo副本集实例取值为\"ReplicaSet\"。
    - GeminiDB Influx 单节点实例取值为\"InfluxdbSingle\"。
    - GeminiDB Influx 集群增强版实例取值为\"EnhancedCluster\"。
    - GeminiDB Cassandra云原生部署模式实例取值为\"CloudNativeCluster\"。
    - GeminiDB Influx 云原生部署模式实例取值为\"CloudNativeCluster\"。
    - GeminiDB Redis云原生部署模式实例取值为\"CloudNativeCluster\"。
    **默认取值：**
    不传该参数，对GeminiDB Cassandra实例默认创建支持经典部署模式实例的参数模板。
  --datastore.type
    optional    string    body    **参数解释：**
    数据库类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GeminiDB Cassandra实例取值为“cassandra”。
    - GeminiDB Mongo实例取值为"mongodb"。
    - GeminiDB Influx实例取值为"influxdb"。
    - GeminiDB Redis实例取值为"redis"。
    - GeminiDB DynamoDB实例取值为"dynamodb"。
    - GeminiDB HBase实例取值为"hbase"。
    **默认取值：**
    不涉及。
  --datastore.version
    optional    string    body    **参数解释：**
    数据库版本。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GeminiDB Cassandra实例支持3.11版本，取值为“3.11”。
    - GeminiDB Mongo实例支持4.0版本，取值为\"4.0\"。
    - GeminiDB Influx实例支持1.8版本，取值\"1.8\"。
    - GeminiDB Redis实例支持5.0版本，取值\"5.0\"。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    参数模板描述。
    **约束限制：**
    最长256个字符，不支持>!<"&'=特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    空。
  --instance_id
    optional    string    body    **参数解释：**
    实例ID。
    **约束限制：**
    实例ID可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    若传入此参数，则会基于此实例的参数信息创建参数模板。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --values.{*}
    optional    string    body    **参数解释：**
    参数值对象，用户基于默认参数模板自定义的参数值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认不修改参数值。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CreateConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore": {
      "mode": "value",
      "type": "value",
      "version": "value"
    },
    "description": "value",
    "instance_id": "value",
    "name": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration.id
    string    参数模板ID。
  configuration.name
    string    参数模板名称。
  configuration.description
    string    参数模板描述。
  configuration.datastore_version_name
    string    数据库版本名称。
  configuration.datastore_name
    string    数据库名称。
  configuration.mode
    string    【参数解释】
    数据库实例类型。
    【取值范围】
    - GeminiDB Mongo 副本集实例取值为"ReplicaSet"。
    - GeminiDB Influx 单节点实例取值为"InfluxdbSingle"。
    - GeminiDB Cassandra云原生部署模式实例取值为"CloudNativeCluster"。
  configuration.created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configuration.updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration": {
    "created": "2017-04-09T08:27:56+0800",
    "datastore_name": "cassandra",
    "datastore_version_name": "3.11",
    "description": "configuration_test",
    "id": "463b4b58d0e84e2b95605dea4552fdpr06",
    "name": "configuration_test",
    "updated": "2017-04-09T08:27:56+0800"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
