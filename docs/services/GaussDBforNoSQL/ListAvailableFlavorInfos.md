# ListAvailableFlavorInfos

查询实例可变更规格。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询个数上限值。
    
    - 取值范围：1~100。
    - 不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
      - 从第一条数据偏移offset条数据后开始查询，默认为0。
      - 取值必须为数字，且不能为负数。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListAvailableFlavorInfos --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例id。
  instance_name
    string    实例名称。
  current_flavor.vcpus
    string    cpu核数。
  current_flavor.ram
    string    内存大小，单位为GB。
  current_flavor.spec_code
    string    规格码。
  current_flavor.az_status.{*}
    string    可用区状态。
  current_flavor.region_status
    string    Region状态。
  optional_flavors.list.[N].vcpus
    string    cpu核数。
  optional_flavors.list.[N].ram
    string    内存大小，单位为GB。
  optional_flavors.list.[N].spec_code
    string    规格码。
  optional_flavors.list.[N].az_status.{*}
    string    可用区状态。
  optional_flavors.list.[N].region_status
    string    Region状态。
  optional_flavors.total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_flavor": {
    "az_status": {
      "az1xahz": "normal",
      "az2xahz": "unknown",
      "az3xahz": "unknown"
    },
    "ram": "16",
    "region_status": null,
    "spec_code": "geminidb.cassandra.xlarge.4",
    "vcpus": "4"
  },
  "instance_id": "094424666ef04f79a2dfbe9f5b8b31a5in06",
  "instance_name": "geminidb_instance_noreuse_0_ZKv2FSkxgoc3F8bGzsaxNg",
  "optional_flavors": {
    "optional_flavor_list": [
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "normal",
          "az4***": "unknown"
        },
        "ram": "8",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.large.4",
        "vcpus": "2"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "32",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.2xlarge.4",
        "vcpus": "8"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "64",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.4xlarge.4",
        "vcpus": "16"
      },
      {
        "az_status": {
          "az1***": "unknown",
          "az2***": "normal",
          "az3***": "unknown"
        },
        "ram": "128",
        "region_status": "normal",
        "spec_code": "geminidb.cassandra.8xlarge.4",
        "vcpus": "32"
      }
    ],
    "total_count": 4
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
