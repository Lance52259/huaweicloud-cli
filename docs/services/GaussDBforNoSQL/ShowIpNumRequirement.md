# ShowIpNumRequirement

查询创建实例或扩容节点时需要的IP数量

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ip-num-requirement`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
