# ShowQuotas

查询单租户在GeminiDB服务下的资源配额。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    optional    string    query    数据库类型。
    取值为“cassandra”，表示查询GeminiDB Cassandra数据库实例配额。
    取值为“mongodb”，表示GeminiDB Mongo查询数据库实例配额。
    取值为“influxdb”，表示查询GeminiDB Influx数据库实例配额。
    取值为“redis”，表示查询GeminiDB Redis数据库实例配额。
    如果不传该参数，表示查询所有数据库实例配额。
  --mode
    optional    string    query    实例类型。
      - 取值为“Cluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis Proxy经典部署模式集群实例类型。
      - 取值为“CloudNativeCluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis云原生部署模式集群实例类型。
      - 取值为“RedisCluster”，表示GeminiDB Redis Cluster经典部署模式集群实例类型。
      - 取值为“Replication”，表示GeminiDB Redis经典部署模式主备实例类型。
      - 取值为“InfluxdbSingle”，表示GeminiDB Influx经典部署模式单节点实例类型。
      - 取值为“ReplicaSet”，表示GeminiDB Mongo副本集实例类型。
      - 如果不传datastore_type参数，自动忽略该参数设置。
  --product_type
    optional    string    query    产品类型。
      -  Capacity 容量型
      -  Standard 标准型
    当查询GeminiDB redis云原生部署模式集群类型配额必传此参数。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额资源类型，当前配额类型仅支持实例类型（instance）。
  quotas.resources.[N].quota
    integer    当前配额值。 取值为0时，表示不限制当前配额值。
  quotas.resources.[N].used
    integer    已使用的资源数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 200,
        "type": "instance",
        "used": 58
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
