# ListHtapFlavor

HTAP查询规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/htap/flavors/{{engine_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --engine_name
    required    string    path    HTAP引擎名。
    取值范围：
    - star-rocks
    - click-house
  --availability_zone_mode
    optional    string    query    可用区模式，当前仅支持single。
  --spec_code
    optional    string    query    规格码，提供后仅查询指定规格码规格信息。
  --version_name
    optional    string    query    数据库版本号，不填默认3.1.6.0。
```

## 请求示例

1. 执行 `hcloud GaussDB ListHtapFlavor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListHtapFlavor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine_name": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_mode": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

```bash
hcloud GaussDB ListHtapFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].type
    string    规格类型，取值为arm、x86和generalX86。
    
    arm：独享型arm规格。
    
    x86：独享型x86规格。
    
    generalX86：通用型X86规格。
  flavors.[N].vcpus
    string    CPU大小。例如：1表示1U。
  flavors.[N].ram
    string    内存大小，单位为GB。
  flavors.[N].id
    string    规格ID，该字段唯一。
  flavors.[N].spec_code
    string    资源规格编码，.同创建指定的flavor_ref。例如：gaussdb.sr-be.xlarge.x86.4。
    
    “gaussdb.sr”代表产品。
    
    “xlarge” 代表计算规格为4U。
    
    “x86” 代表CPU架构为x86。
    
    “4” 表示vCPU和内存为1:4。
  flavors.[N].version_name
    string    数据库版本号。
  flavors.[N].instance_mode
    string    实例类型。目前仅支持Cluster、Single。
  flavors.[N].az_status.{*}
    string    规格所在AZ的状态，包含以下状态：
    
    normal：在售。
    
    unsupported：暂不支持该规格。
    
    sellout：售罄。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "de565db8-0a96-37ea-9388-61167624712c",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.sr-be.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "afef3bfd-ac7c-32e1-ba44-c388acbb196a",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.sr-fe.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "c50e8e15-f2fc-3b40-aca6-c98f07ce2ce0",
      "instance_mode": "Cluster",
      "ram": "32",
      "spec_code": "gaussdb.sr-be.2xlarge.x86.4",
      "type": "x86",
      "vcpus": "8",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "24059750-4280-3ee5-a44b-488b924633b4",
      "instance_mode": "Cluster",
      "ram": "32",
      "spec_code": "gaussdb.sr-fe.2xlarge.x86.4",
      "type": "x86",
      "vcpus": "8",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "a48c63dc-5563-3813-9e13-39d3301e56f4",
      "instance_mode": "Cluster",
      "ram": "64",
      "spec_code": "gaussdb.sr-be.4xlarge.x86.4",
      "type": "x86",
      "vcpus": "16",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "0ef44c01-f7a1-30f5-9f05-9e47094e8c1f",
      "instance_mode": "Cluster",
      "ram": "64",
      "spec_code": "gaussdb.sr-fe.4xlarge.x86.4",
      "type": "x86",
      "vcpus": "16",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "2bf6aa50-50da-3f27-91af-a8c873070537",
      "instance_mode": "Cluster",
      "ram": "128",
      "spec_code": "gaussdb.sr-fe.8xlarge.x86.4",
      "type": "x86",
      "vcpus": "32",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "normal",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "9f52a065-aa93-371a-9975-959fedf6e24f",
      "instance_mode": "Cluster",
      "ram": "128",
      "spec_code": "gaussdb.sr-be.8xlarge.x86.4",
      "type": "x86",
      "vcpus": "32",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "709822e4-567f-3e85-b4af-cb099206c8e2",
      "instance_mode": "Cluster",
      "ram": "256",
      "spec_code": "gaussdb.sr-fe.16xlarge.x86.4",
      "type": "x86",
      "vcpus": "64",
      "version_name": "8.0"
    },
    {
      "az_status": {
        "cn-southwest-244a": "unsupported",
        "cn-southwest-244b": "normal",
        "cn-southwest-244c": "normal",
        "cn-southwest-244d": "normal"
      },
      "id": "4e56e208-0226-34bb-b84d-035ab0497824",
      "instance_mode": "Cluster",
      "ram": "256",
      "spec_code": "gaussdb.sr-be.16xlarge.x86.4",
      "type": "x86",
      "vcpus": "64",
      "version_name": "8.0"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280434",
  "error_msg": "Invalid specification code."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
