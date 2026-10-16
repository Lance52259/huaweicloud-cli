# ListFlavors

在创建缓存实例时，需要配置订购的产品规格编码（spec_code），可通过该接口查询产品规格，查询条件不选时默认查询全部。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cache_mode
    optional    string    query    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    - ha_rw_split： 表示读写分离实例
  --capacity
    optional    string    query    缓存容量（G Byte）。
    - Redis3.0：单机和主备类型实例取值：2、4、8、16、32、64。Proxy集群实例规格支持64、128、256、512和1024。
    - Redis4.0和Redis5.0：单机和主备类型实例取值：0.125、0.25、0.5、1、2、4、8、16、32、64。Cluster集群实例规格支持24、32、48、64、96、128、192、256、384、512、768、1024。
    - Memcached：单机和主备类型实例取值：2、4、8、16、32、64。
  --cpu_type
    optional    string    query    CPU架构类型。取值范围如下：
    - x86_64：X86架构
    - aarch64：ARM架构
  --engine
    optional    string    query    缓存引擎类型。取值范围如下：
    - Redis
    - Memcached
  --engine_version
    optional    string    query    缓存版本，当缓存引擎为Redis时，取值范围如下：
    - 3.0
    - 4.0
    - 5.0
  --instance_id
    optional    string    query    缓存实例ID，根据该字段可查询出实例可变更的规格
  --spec_code
    optional    string    query    产品规格编码。
```

## 请求示例

1. 执行 `hcloud DCS ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cache_mode": "value",
    "capacity": "value",
    "cpu_type": "value",
    "engine": "value",
    "engine_version": "value",
    "instance_id": "value",
    "spec_code": "value"
  }
}
```

```bash
hcloud DCS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].spec_code
    string    产品规格编码。
  flavors.[N].cloud_service_type_code
    string    云服务类型编码。
  flavors.[N].cloud_resource_type_code
    string    云资源类型编码。
  flavors.[N].cache_mode
    string    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    - ha_rw_split： 表示读写分离实例
  flavors.[N].engine
    string    缓存引擎类型。
  flavors.[N].engine_version
    string    缓存版本，当缓存引擎为Redis时，取值为3.0、4.0或5.0。
  flavors.[N].product_type
    string    Redis缓存实例的产品类型。取值当前仅支持：
    generic：标准类型
  flavors.[N].cpu_type
    string    CPU架构类型。取值范围如下：
    - x86_64：X86架构
    - aarch64: ARM架构
  flavors.[N].storage_type
    string    存储类型，取值当前仅支持：
    DRAM:内存存储
  flavors.[N].capacity.[N]
    array<string>    缓存容量（G Byte）。
  flavors.[N].billing_mode.[N]
    array<string>    计费模式，取值范围如下：
    - Hourly：按需计费
    - Monthly: 包月计费
    - Yearly: 包周期计费
  flavors.[N].tenant_ip_count
    integer    租户侧IP数量。
  flavors.[N].pricing_type
    string    定价类型，取值如下：
    - tier: 阶梯定价，一个规格对应多个容量
    - normal: 规格和容量一一对应
  flavors.[N].is_dec
    boolean    是否支持专属云。
  flavors.[N].attrs.[N].capacity
    string    缓存容量（G Byte）。
  flavors.[N].attrs.[N].name
    string    额外信息名，取值范围如下：
    - sharding_num：该规格实例支持的分片数。
    - proxy_num：该规格Proxy实例支持的Proxy节点数量。如果不是Proxy实例，该参数为0。
    - db_number：该规格实例的DB数量。
    - max_memory：实际可使用的最大内存。
    - max_connections：该规格支持的最大连接数。
    - max_clients：该规格支持的最大客户端数，一般等于最大连接数。
    - max_bandwidth：该规格支持的最大带宽。
    - max_in_bandwidth：该规格支持的最大接入带宽，一般等于最大带宽。
  flavors.[N].attrs.[N].value
    string    额外信息值。
  flavors.[N].flavors_available_zones.[N].capacity
    string    缓存容量（G Byte）。
  flavors.[N].flavors_available_zones.[N].unit
    string    缓存容量单位。
  flavors.[N].flavors_available_zones.[N].available_zones.[N]
    array<string>    可用区信息。
  flavors.[N].flavors_available_zones.[N].az_codes.[N]
    array<string>    有资源的可用区编码。
  flavors.[N].replica_count
    integer    副本数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "attrs": [
        {
          "capacity": 1,
          "name": "max_memory",
          "value": 1
        },
        {
          "capacity": 1,
          "name": "max_connections",
          "value": 10000
        },
        {
          "capacity": 1,
          "name": "sharding_num",
          "value": 1
        },
        {
          "capacity": 1,
          "name": "proxy_num",
          "value": 0
        },
        {
          "capacity": 1,
          "name": "db_number",
          "value": 256
        },
        {
          "capacity": 1,
          "name": "max_clients",
          "value": 10000
        },
        {
          "capacity": 1,
          "name": "max_bandwidth",
          "value": 80
        }
      ],
      "billing_mode": [
        "Hourly",
        "Monthly",
        "Yearly"
      ],
      "cache_mode": "single",
      "capacity": [
        1
      ],
      "cloud_resource_type_code": "hws.resource.type.dcs3",
      "cloud_service_type_code": "hws.resource.type.dcs3",
      "cpu_type": "aarch64",
      "engine": "redis",
      "engine_version": "4.0;5.0",
      "flavors_available_zones": [
        {
          "available_zones": [
            "d539378ec1314c85b76fefa3f7071458"
          ],
          "az_codes": [
            "cn-north-7c"
          ],
          "capacity": 1,
          "unit": "GB"
        }
      ],
      "is_dec": false,
      "pricing_type": "normal",
      "product_type": "generic",
      "replica_count": 1,
      "spec_code": "redis.single.au1.large.1",
      "storage_type": "DRAM",
      "tenant_ip_count": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
