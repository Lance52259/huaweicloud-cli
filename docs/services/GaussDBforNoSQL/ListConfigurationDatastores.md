# ListConfigurationDatastores

查询支持参数模板的接口信息

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/datastores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListConfigurationDatastores --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastores.[N].datastore_name
    string    数据库引擎。
  datastores.[N].version
    string    数据库引擎版本。
  datastores.[N].mode
    string    数据库实例类型。
    **取值范围：**
    取值为“Cluster”，表示GeminiDB Cassandra经典部署模式集群、GeminiDB Influx经典部署模式集群、GeminiDB Redis Proxy集群经典部署模式集群实例类型。
    取值为“CloudNativeCluster”, 表示GeminiDB Cassandra云原生部署模式实例类型。
    取值为“InfluxdbSingle”，表示GeminiDB Influx经典部署模式单节点类型实例类型。
    取值为“ReplicaSet”，表示GeminiDB Mongo副本集实例类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastores": [
    {
      "datastore_name": "mongodb",
      "mode": "ReplicaSet",
      "version": "4.0"
    },
    {
      "datastore_name": "influxdb",
      "mode": "InfluxdbCluster",
      "version": "1.8"
    },
    {
      "datastore_name": "cassandra",
      "mode": "ReplicaCircle",
      "version": "3.11"
    },
    {
      "datastore_name": "redis",
      "mode": "RedisCluster",
      "version": "5.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
