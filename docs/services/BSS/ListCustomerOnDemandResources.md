# ListCustomerOnDemandResources

合作伙伴可以查询关联的代售类客户已开通的按需资源。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/on-demand-resources/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --customer_id
    required    string    body    客户账号ID。 您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --effective_time_begin
    optional    string    body    生效时间的开始时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --effective_time_end
    optional    string    body    生效时间的结束时间 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。如果需要查询云经销商子客户的按需资源列表，必须携带该字段，除此之外，此参数不做处理。否则只能查询自己的子客户按需资源。
  --limit
    optional    integer    body    一次查询的条数，默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --region_code
    optional    string    body    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --resource_ids.[N]
    optional    array<string>    body    资源ID批量查询。 用于查询指定资源ID对应的资源。 最多支持同时传递50个ID的列表。 此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件。
  --service_type_code
    optional    string    body    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --status
    optional    integer    body    资源状态： 1：正常（已开通）2：宽限期3：冻结中4：变更中5：正在关闭6：已关闭 此参数不携带或携带值为null时，不作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListCustomerOnDemandResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerOnDemandResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "customer_id": "c9e731c4663646988ef4cdb3122837b6",
    "effective_time_begin": "2019-05-15T18:49:32Z",
    "effective_time_end": "2020-05-15T18:49:32Z",
    "indirect_partner_id": "051a8a834180d3fb0f25c006b1998800",
    "limit": "10",
    "offset": "0",
    "region_code": "cn-north-1",
    "resource_ids": [
      {}
    ],
    "service_type_code": "hws.service.type.obs",
    "status": "1"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListCustomerOnDemandResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].customer_id
    string    客户账号ID。
  resources.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  resources.[N].availability_zone_code
    string    所属可用区的编码。
  resources.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  resources.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  resources.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  resources.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_name
    string    资源实例名称。
  resources.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  resources.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。
  resources.[N].status
    integer    资源状态： 1：正常（已开通）2：宽限期3：冻结中4：变更中5：正在关闭6：已关闭
  resources.[N].resource_spec_code
    string    云服务产品的资源规格。如果是VM的资源规格，则需要在规格后面添加“.win”或“.linux”，例如“s2.small.1.linux”。
  resources.[N].resource_info
    string    按需资源的容量大小。 格式如："resourceInfo": "{\"specSize\":40.0}"
  resources.[N].product_spec_desc
    string    产品规格描述。例如： 虚拟机：“通用计算增强型|c6.2xlarge.4|8vCPUs|32GB|linux”硬盘：“云硬盘_SATA_LXH01|40.0GB”
  total_count
    integer    查询总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "availability_zone_code": "cn-east-2-a",
      "customer_id": "0846606cf580d45f0fd6c01e10c07540",
      "effective_time": "2020-04-02T08:56:26Z",
      "expire_time": "2020-05-02T08:56:26Z",
      "product_spec_desc": "High IO|40.0GB",
      "region_code": "cn-east-2",
      "resource_id": "batch-volume-16380-00024604",
      "resource_info": "{\"specSize\":2235.0}",
      "resource_name": "batch-volume",
      "resource_spec_code": "SATA",
      "resource_type_code": "hws.resource.type.volume",
      "service_type_code": "hws.service.type.ebs",
      "status": 1
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
