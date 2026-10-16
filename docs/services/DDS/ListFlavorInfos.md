# ListFlavorInfos

查询指定条件下的实例规格信息。

- 云服务：DDS（DDS）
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
    optional    string    query    数据库版本类型。取值为“DDS-Community”。
  --engine_version
    optional    string    query    数据库版本号。
  --limit
    optional    integer    query    查询规格信息上限值。
      - 取值范围: 1~100。
      - 不传该参数时，默认查询前100条规格信息。
  --offset
    optional    integer    query    索引位置，偏移量。
      - 从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
      - 取值必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DDS ListFlavorInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListFlavorInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_name": "value",
    "engine_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDS ListFlavorInfos --cli-profile=profileName --cli-jsonInput=request.json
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
  flavors.[N].type
    string    节点类型。文档数据库包含以下几种节点类型：
    - mongos
    - shard
    - config
    - replica
    - single
    - readonly
  flavors.[N].vcpus
    string    CPU核数。
  flavors.[N].ram
    string    内存大小，单位为兆字节。
  flavors.[N].spec_code
    string    资源规格编码。例如：dds.mongodb.c6.xlarge.2.shard。
    
    - “dds”表示文档数据库服务产品。
    - “c6.xlarge.2”表示节点性能规格，为高内存类型。
    - “shard”表示节点类型。
  flavors.[N].az_status
    object    '支持该规格的可用区ID。'
    示例：["cn-east-2a","cn-east-2b","cn-east-2c"]。
  flavors.[N].engine_versions.[N]
    array<string>    数据库版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "8",
      "spec_code": "dds.mongodb.c6.xlarge.2.shard",
      "type": "shard",
      "vcpus": "4"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config",
      "vcpus": "2"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "4",
      "spec_code": "dds.mongodb.c6.medium.4.repset",
      "type": "replica",
      "vcpus": "1"
    },
    {
      "engine_name": "DDS-Community",
      "engine_versions": [
        "3.4",
        "4.0"
      ],
      "ram": "64",
      "spec_code": "dds.mongodb.c6.4xlarge.4.single",
      "type": "single",
      "vcpus": "16"
    }
  ],
  "total_count": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
