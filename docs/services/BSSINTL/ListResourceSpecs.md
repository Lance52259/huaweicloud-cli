# ListResourceSpecs

功能描述：根据云服务类型、资源类型、区域等条件查询资源规格列表

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/products/resource-specs-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    |参数名称：语言| |参数的约束及描述：非必填，忽略大小写，默认zh_cn，枚举：zh_cn：中文 en_us：英文|
  --charge_mode
    required    string    body    |参数名称：计费模式| |参数的约束及描述：必填，1：包年/包月，3：按需|
  --cloud_service_type
    required    string    body    |参数名称：云服务类型编码| |参数的约束及描述：必填，云服务类型编码|
  --region_code
    required    string    body    |参数名称：区域编码| |参数的约束及描述：必填，区域编码|
  --resource_type
    required    string    body    |参数名称：资源类型编码| |参数的约束及描述：必填，资源类型编码|
  --filters.[N].key
    optional    string    body    |参数名称：过滤条件键| |参数的约束及描述：必填，仅支持RESOURCE_SPEC|
  --filters.[N].value
    optional    string    body    |参数名称：过滤条件值| |参数的约束及描述：必填，过滤条件值|
  --limit
    optional    integer    body    |参数名称：查询条数| |参数的约束及描述：非必填，取值范围1-100，默认值100|
  --marker
    optional    string    body    |参数名称：翻页信息| |参数的约束及描述：非必填，首页查询不携带此参数，非首页查询传入上一页响应返回的next_marker|
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL ListResourceSpecs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListResourceSpecs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charge_mode": "1",
    "cloud_service_type": "hws.service.type.ec2",
    "filters": [
      {
        "key": "RESOURCE_SPEC",
        "value": "c3.large.4"
      }
    ],
    "limit": 100,
    "marker": "1",
    "region_code": "cn-north-1",
    "resource_type": "hws.resource.type.vm"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL ListResourceSpecs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    |参数名称：向后分页标识符| |参数的约束及描述：向后分页标识符，下一页数据的起始marker，有值代表有下一页，为null代表无下一页|
  cloud_service_basics.[N].cloud_service_type
    string    |参数名称：云服务类型编码| |参数的约束及描述：云服务类型编码|
  cloud_service_basics.[N].cloud_service_type_name
    string    |参数名称：云服务类型名称| |参数的约束及描述：云服务类型名称|
  cloud_service_basics.[N].resource_type
    string    |参数名称：资源类型编码| |参数的约束及描述：资源类型编码|
  cloud_service_basics.[N].resource_type_name
    string    |参数名称：资源类型名称| |参数的约束及描述：资源类型名称|
  cloud_service_basics.[N].resource_spec
    string    |参数名称：资源规格编码| |参数的约束及描述：资源规格编码|
  cloud_service_basics.[N].resource_spec_name
    string    |参数名称：资源规格名称| |参数的约束及描述：资源规格名称|
  cloud_service_basics.[N].charge_mode
    string    |参数名称：计费模式| |参数的约束及描述：1：包年/包月，3：按需|
  cloud_service_basics.[N].region_code
    string    |参数名称：区域编码| |参数的约束及描述：区域编码|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_service_basics": [
    {
      "charge_mode": 3,
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "Elastic Cloud Server",
      "region_code": "ap-southeast-1",
      "resource_spec": "ac3.2xlarge.2.linux",
      "resource_spec_name": "ARM Enhaced General Computing|ac3.2xlarge.2|8vCPUs|14.5GB|linux",
      "resource_type": "hws.resource.type.vm",
      "resource_type_name": "Cloud Host"
    }
  ],
  "page_info": {
    "next_marker": "ac3.2xlarge.2.linux"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
