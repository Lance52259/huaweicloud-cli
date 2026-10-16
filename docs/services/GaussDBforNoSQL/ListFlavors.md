# ListFlavors

查询指定条件下的所有实例规格信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/flavors`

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
  --region
    optional    string    query    实例所在区域。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListFlavors --cli-profile=profileName --project_id=value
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
