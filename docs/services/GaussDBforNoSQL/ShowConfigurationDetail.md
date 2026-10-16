# ShowConfigurationDetail

获取指定参数模板的详细信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板ID。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowConfigurationDetail --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数模板ID。
  name
    string    参数模板名称。
  description
    string    参数模板描述。
  datastore_version_name
    string    数据库版本名称。
  datastore_name
    string    数据库名称。
  mode
    string    【参数解释】
    数据库实例类型。
    【取值范围】
    GeminiDB Cassandra经典部署模式集群类型为"Cluster"。
    GeminiDB Cassandra云原生部署模式集群类型为"CloudNativeCluster"。
    GeminiDB Mongo副本集类型为"ReplicaSet"。
    GeminiDB Mongo集群类型为"Sharding"。
    GeminiDB Influx经典部署模式集群类型为"Cluster"。
    GeminiDB Redis经典部署模式集群类型为“Cluster”。
  created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configuration_parameters.[N].name
    string    参数名称。
  configuration_parameters.[N].value
    string    参数值。
  configuration_parameters.[N].restart_required
    boolean    是否需要重启。
    - 取值为“false”，不需要重启。
    - 取值为“true”，需要重启。
  configuration_parameters.[N].readonly
    boolean    是否只读。
    - 取值为“false”，非只读参数。
    - 取值为“true”，只读参数。
  configuration_parameters.[N].value_range
    string    参数值范围，如integer取值0-1、boolean取值true|false等。
  configuration_parameters.[N].type
    string    参数类型，取值为“string”、“integer”、“boolean”、“list”或“float”之一。
  configuration_parameters.[N].description
    string    参数描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_parameters": [
    {
      "description": "Number of concurrent read threads.",
      "name": "concurrent_reads",
      "readonly": true,
      "restart_required": true,
      "type": "integer",
      "value": "64",
      "value_range": "4-512"
    }
  ],
  "created": "2017-05-05T04:40:51+0800",
  "datastore_name": "cassandra",
  "datastore_version_name": "3.11",
  "description": "Default parameter group for cassandra 3.11",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr06",
  "name": "default-cassandra-3.11",
  "updated": "2017-05-05T04:40:51+0800"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
