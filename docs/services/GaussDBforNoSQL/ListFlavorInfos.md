# ListFlavorInfos

查询指定条件下的实例规格信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_name
    optional    string    query    数据库类型。
      - 取值为“cassandra”，表示查询GeminiDB Cassandra数据库实例支持的规格。
      - 取值为“mongodb”，表示查询GeminiDB Mongo数据库实例支持的规格。
      - 取值为“influxdb”，表示查询GeminiDB Influx数据库实例支持的规格。
      - 取值为“redis”，表示查询GeminiDB Redis数据库实例支持的规格。
      - 如果不传该参数，默认为“cassandra”。
  --limit
    optional    integer    query    查询规格信息上限值。
      - 取值范围: 1~100。
      - 不传该参数时，默认查询前100条规格信息。
  --mode
    optional    string    query    - 取值为“CloudNativeCluster”, 表示查询云原生部署模式支持的规格。
    - 取值为“EnhancedCluster”, 表示查询GeminiDB Influx经典部署模式集群增强版实例支持的规格。
    - 不传该参数表示查询数据库类型下的所有经典部署模式支持的规格。
  --offset
    optional    integer    query    索引位置，偏移量。
      - 从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
      - 取值必须为数字，不能为负数。
  --product_type
    optional    string    query    产品类型。
      - Standard 标准型
      - Capacity 容量型
    当创建GeminiDB Redis云原生部署模式集群类型必传此参数。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListFlavorInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListFlavorInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_name": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "product_type": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListFlavorInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  flavors.[N].engine_name
    string    引擎名称。
  flavors.[N].engine_version
    string    引擎版本。
  flavors.[N].vcpus
    string    CPU核数。
  flavors.[N].ram
    string    内存大小，单位为兆字节。
  flavors.[N].spec_code
    string    资源规格编码。例如：geminidb.cassandra.8xlarge.4
      - “geminidb.cassandra”表示云数据库GeminiDB的Cassandra数据库产品。
      - “8xlarge.4”表示节点性能规格。
  flavors.[N].availability_zone.[N]
    array<string>    支持该规格的可用区ID。
      - 该字段已废弃，请不要使用。
  flavors.[N].az_status
    object    规格在可用区内的状态，包含以下状态：
      - normal，在售。
      - unsupported，暂不支持该规格。
      - sellout，售罄。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "normal",
        "az2": "unsupported"
      },
      "engine_name": "cassandra",
      "engine_version": "3.11",
      "ram": "16",
      "spec_code": "geminidb.cassandra.xlarge.4",
      "vcpus": "4"
    },
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "unsupported",
        "az2": "normal"
      },
      "engine_name": "cassandra",
      "engine_version": "3.11",
      "ram": "32",
      "spec_code": "geminidb.cassandra.2xlarge.4",
      "vcpus": "8"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
