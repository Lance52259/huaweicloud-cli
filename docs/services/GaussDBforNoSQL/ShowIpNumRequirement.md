# ShowIpNumRequirement

查询创建实例或扩容节点时需要的IP数量

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ip-num-requirement`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_num
    required    integer    query    创建实例或扩容节点的个数。最大支持输入200。
  --engine_name
    optional    string    query    数据库引擎名称。没有传入实例ID的时候该字段为必传。
      - 取值为“cassandra”，表示GeminiDB Cassandra数据库引擎。
      - 取值为“mongodb”，表示GeminiDB Mongo数据库引擎。
      - 取值为“influxdb”，表示GeminiDB Influx数据库引擎。
      - 取值为“redis”，表示GeminiDB Redis数据库引擎。
  --instance_id
    optional    string    query    实例Id，可以调用5.3.3 查询实例列表和详情接口获取。如果未申请实例，可以调用5.3.1 创建实例接口创建。
  --instance_mode
    optional    string    query    实例类型。没有传入实例ID的时候该字段为必传。
      -  取值为“Cluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis Proxy经典部署模式集群实例类型。
      -  取值为“CloudNativeCluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis云原生部署模式集群实例类型。
      -  取值为“RedisCluster”，表示GeminiDB Redis Cluster经典部署模式集群实例类型。
      -  取值为“Replication”，表示GeminiDB Redis经典部署模式主备实例类型。
      -  取值为“InfluxdbSingle”，表示GeminiDB Influx经典部署模式单节点实例类型。
      -  取值为“ReplicaSet”，表示GeminiDB Mongo副本集实例类型。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_name": "value",
    "instance_id": "value",
    "instance_mode": "value",
    "node_num": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    消耗的IP个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
