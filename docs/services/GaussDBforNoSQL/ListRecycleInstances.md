# ListRecycleInstances

查询回收站所有引擎的实例列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/recycle-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --limit
    optional    integer    query    **参数解释：**
    查询个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    索引位置偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制：**
    大于或等于0。
    **取值范围：**
    不涉及。
    **默认取值：**
    0，表示从第一条数据开始查询。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
  instances.[N].id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及。
  instances.[N].name
    string    **参数解释：**
    实例名称。
    **取值范围：**
    不涉及。
  instances.[N].mode
    string    **参数解释：**
    实例类型。
    **取值范围：**
    - 取值为“Cluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis Proxy经典部署模式集群实例类型。
    - 取值为“CloudNativeCluster”，表示GeminiDB Cassandra、GeminiDB Influx、GeminiDB Redis云原生部署模式集群实例类型。
    - 取值为“RedisCluster”，表示GeminiDB Redis Cluster经典部署模式集群实例类型。
    - 取值为“Replication”，表示GeminiDB Redis经典部署模式主备实例类型。
    - 取值为“InfluxdbSingle”，表示GeminiDB Influx经典部署模式单节点实例类型。
    - 取值为“ReplicaSet”，表示GeminiDB Mongo副本集实例类型。
  instances.[N].product_type
    string    **参数解释：**
    产品类型。
    **取值范围：**
    GeminiDB Redis云原生部署模式集群涉及此字段，取值：
      -  Standard 标准型
      -  Capacity 容量型
  instances.[N].data_store.type
    string    数据库类型。
      - 取值为“cassandra”，表示GeminiDB Cassandra数据库实例。
      - 取值为“mongodb”，表示GeminiDB Mongo数据库实例。
      - 取值为“influxdb”，表示GeminiDB Influx数据库实例。
      - 取值为“redis”，表示GeminiDB Redis数据库实例。
  instances.[N].data_store.version
    string    数据库版本。
  instances.[N].charge_type
    string    **参数解释：**
    计费方式。
    **取值范围：**
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  instances.[N].enterprise_project_id
    string    **参数解释：**
    企业项目ID，取值为“0”，表示为default企业项目
    **取值范围：**
    不涉及。
  instances.[N].backup_id
    string    **参数解释：**
    备份ID。
    **取值范围：**
    不涉及。
  instances.[N].created_at
    string    **参数解释：**
    实例创建时间。
    **取值范围：**
    不涉及。
  instances.[N].deleted_at
    string    **参数解释：**
    实例删除时间。
    **取值范围：**
    不涉及。
  instances.[N].retained_until
    string    **参数解释：**
    回收备份保留截止时间。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
      "charge_mode": "postPaid",
      "created_at": "2022-01-01T10:00:00",
      "datastore": {
        "type": "cassandra",
        "version": "3.11"
      },
      "deleted_at": "2022-02-01T11:00:00",
      "enterprise_project_id": "0",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605in02",
      "mode": "Cluster",
      "name": "test",
      "retained_until": "2022-02-02T11:00:00"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
