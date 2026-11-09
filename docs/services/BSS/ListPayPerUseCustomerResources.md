# ListPayPerUseCustomerResources

功能描述：伙伴/客户在伙伴/客户自建平台查询某个或所有的包年/包月资源

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/orders/suscriptions/resources/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --customer_id
    optional    string    body    客户账号ID，非必填，范围限制:0-64，伙伴查询子客户包年/包月资源列表时必须携带该字段。除此之外，此参数不做处理。
  --expire_time_begin
    optional    string    body    查询指定时间段内失效的资源列表，时间段的起始时间，UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件，返回其他条件匹配的记录。
  --expire_time_end
    optional    string    body    查询指定时间段内失效的资源列表，时间段的结束时间，UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件，返回其他条件匹配的记录。
  --limit
    optional    integer    body    每次查询的条数。默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --only_main_resource
    optional    integer    body    是否只查询主资源，该参数对于请求参数是子资源ID的时候无效，如果resource_ids是子资源ID，只能查询自己。 0：查询主资源及附属资源。1：只查询主资源。 默认值为0。  说明： 主资源是指有关联的几个资源中，处于主导位置的资源。 对于ECS而言，虚拟机VM是主资源，磁盘EVS是辅资源。对于VPC而言，共享带宽的情况下，带宽为主资源，对应的从资源为弹性IP（可能包含多个IP）；独享带宽的情况下，弹性IP为主资源，对应的从资源为带宽。
  --order_id
    optional    string    body    订单号。查询指定订单下的资源。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件，返回其他条件匹配的记录。  说明： 使用特殊字符进行查询的时候，请注意进行URL编码转换，如“%”的转码应为“%25”。
  --resource_ids.[N]
    optional    array<string>    body    资源ID列表。 查询指定资源ID的资源（当only_main_resource=0时，查询指定资源及其附属资源）。最大支持50个ID同时作为条件查询。 此参数不携带或携带值为空列表时，不作为筛选条件，返回其他条件匹配的记录。不支持携带值为null。  说明： 资源ID是指开通资源以后，云服务针对该资源分配的标志，譬如云主机ECS的资源ID是server_id。
  --service_type_code
    optional    string    body    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。 此参数不携带、携带值为null，不作为筛选条件。此参数不允许为空串，有参数校验。
  --status_list.[N]
    optional    array<integer>    body    资源状态。 查询指定状态的资源。多个状态以英文逗号分隔。 2：使用中3：已关闭4：已冻结5：已过期 此参数不携带或携带值为空列表时，不作为筛选条件，返回所有状态的资源列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListPayPerUseCustomerResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListPayPerUseCustomerResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "customer_id": "0930b12c4******1f5720",
    "expire_time_begin": "2020-01-25T15:59:59Z",
    "expire_time_end": "2020-01-25T15:59:59Z",
    "limit": "10",
    "offset": "0",
    "only_main_resource": "1",
    "order_id": "CS1905251035OA1AF",
    "resource_ids": [
      {}
    ],
    "service_type_code": "hws.service.type.obs",
    "status_list": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListPayPerUseCustomerResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    标识要开通资源的内部ID，资源开通以后生成的ID为resource_id。
  data.[N].resource_id
    string    资源ID。
  data.[N].resource_name
    string    资源实例名。
  data.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  data.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  data.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。
  data.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  data.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  data.[N].resource_spec_code
    string    云服务产品的资源规格。如果是VM的资源规格，则需要在规格后面添加“.win”或“.linux”，例如“s2.small.1.linux”。
  data.[N].project_id
    string    资源项目ID。
  data.[N].product_id
    string    产品ID。
  data.[N].parent_resource_id
    string    父资源ID。
  data.[N].is_main_resource
    integer    是否是主资源。 0：非主资源1：主资源
  data.[N].status
    integer    资源状态。状态说明请参见资源状态说明。 2：使用中3：已关闭（页面不展示这个状态）4：已冻结5：已过期
  data.[N].effective_time
    string    资源生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  data.[N].expire_time
    string    资源过期时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  data.[N].expire_policy
    integer    资源到期后的扣费策略： 0：到期进入宽限期1：到期转按需2：到期后自动删除（从生效中直接删除）3：到期后自动续费4：到期后冻结5：到期后删除（从保留期删除）  说明： 只有“3”表示该资源是自动续订，其他情况下，都是非自动续订下的到期策略。
  data.[N].product_spec_desc
    string    产品规格描述
  data.[N].spec_size
    number    线性大小
  data.[N].spec_size_measure_id
    integer    线性大小单位
  data.[N].update_time
    string    |参数名称：资源更新时间。| |参数约束及描述：资源更新时间。UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ，如“2019-12-25T07:32:04Z”。|
  data.[N].enterprise_project.id
    string    |参数名称：企业项目id| |参数约束及描述：最大长度256|
  data.[N].enterprise_project.name
    string    |参数名称：企业项目名称| |参数约束及描述：最大长度256|
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "effective_time": "2020-05-03T09:11:10Z",
      "enterprise_project": {
        "id": "0",
        "name": "default"
      },
      "expire_policy": 0,
      "expire_time": "2020-06-03T09:11:10Z",
      "id": "01154-54600027-0",
      "is_main_resource": 1,
      "parent_resource_id": "9ad02e1ad3394d1bb3da48890fbc4c06",
      "product_id": "2fd338aca5ae4a01aac81deaa900e441",
      "product_spec_desc": "超高IO|100.0GB",
      "project_id": "1dd89a5fe99e4cca80edca61e737477a",
      "region_code": "cn-south-1",
      "resource_id": "0A063A11905F42BC8548E65D0089A905",
      "resource_name": "0A063A11905F42BC8548E65D0089A905name",
      "resource_spec_code": "SSD",
      "resource_type_code": "hws.resource.type.volume",
      "service_type_code": "hws.service.type.ebs",
      "spec_size": 100,
      "spec_size_measure_id": 17,
      "status": 2,
      "update_time": "2020-06-03T09:11:10Z"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
