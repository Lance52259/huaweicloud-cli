# ListFreeResourceInfos

客户在伙伴销售平台查询客户的资源包列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v3/payments/free-resources/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --enterprise_project_id
    optional    string    body    企业项目ID。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --limit
    optional    integer    body    每次查询的记录数，默认为10。
  --offset
    optional    integer    body    偏移量，从0开始，默认为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --order_id
    optional    string    body    订单ID。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --product_id
    optional    string    body    产品ID，即资源包ID。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --product_name
    optional    string    body    产品名称，即资源包名称。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --region_code
    optional    string    body    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --service_type_code_list.[N]
    optional    array<string>    body    云服务类型编码列表，大小写不敏感。 例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。 此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件，返回其他条件匹配的记录。
  --status
    optional    integer    body    状态： 0：未生效1：生效中2：已用完3：已失效4：已退订 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListFreeResourceInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListFreeResourceInfos --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enterprise_project_id": 0,
    "limit": 10,
    "offset": 0,
    "order_id": "TCB0701025VC5DIOIA7U7A9DLO0A1",
    "product_id": "00301-46032-0--0_merge",
    "product_name": "OBS存储包 100GB_包月",
    "region_code": "cn-north-1",
    "service_type_code_list": [
      {}
    ],
    "status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListFreeResourceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  free_resource_packages.[N].order_instance_id
    string    订购资源包产品后，系统生成的ID，是这个资源包列表的标识字段。
  free_resource_packages.[N].order_id
    string    订单ID，如果source_type为“1：软开云赠送”，该字段为空。
  free_resource_packages.[N].product_id
    string    产品ID，即资源包ID。
  free_resource_packages.[N].product_name
    string    产品名称，即资源包名称。
  free_resource_packages.[N].enterprise_project_id
    string    企业项目ID。
  free_resource_packages.[N].enterprise_project_scope
    integer    企业项目应用范围： 0：应用所有1：应用到具体企业项目
  free_resource_packages.[N].effective_time
    string    生效时间，购买资源包的时间，格式UTC。
  free_resource_packages.[N].expire_time
    string    失效时间，资源包到期时间，格式UTC。
  free_resource_packages.[N].status
    integer    状态： 0：未生效1：生效中2：已用完3：已失效4：已退订
  free_resource_packages.[N].service_type_code
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用查询云服务类型列表接口获取。
  free_resource_packages.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  free_resource_packages.[N].region_code
    string    云服务区编码，例如：“cn-north-1”。具体请参见地区和终端节点对应云服务的“区域”列的值。
  free_resource_packages.[N].source_type
    integer    资源包的来源类型： 0：订单1：软开云赠送
  free_resource_packages.[N].bundle_type
    string    套餐绑定类型： ATOMIC_PKG：原子套餐BUNDLE_PKG：组合套餐
  free_resource_packages.[N].quota_reuse_mode
    integer    使用模式。 1：可重置表示购买的资源包能够按照一定的周期恢复使用量。例如购买一个1年的按需资源包，使用量是40G，可重置，重置周期为1个月，表示1年内每个月会给予40G的使用量。 2：不可重置表示购买的资源包的使用量不会恢复。例如购买一个1年的按需资源包，使用量是40G，不可重置，表示1年内一共给予40G的使用量。
  free_resource_packages.[N].free_resources.[N].free_resource_id
    string    资源项ID，一个资源包中会含有多个资源项，一个使用量类型对应一个资源项。
  free_resource_packages.[N].free_resources.[N].usage_type_name
    string    使用量类型名称。
  free_resource_packages.[N].free_resources.[N].amount
    string    资源剩余额度，针对可重置资源包，是指当前重置周期内的剩余量。
  free_resource_packages.[N].free_resources.[N].original_amount
    string    资源原始额度，针对可重置资源包，是指每个重置周期内的总量。
  free_resource_packages.[N].free_resources.[N].measure_id
    integer    度量单位，免费资源套餐额度度量单位。您可以调用查询度量单位列表接口获取。
  total_count
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "free_resource_packages": [
    {
      "bundle_type": "ATOMIC_PKG",
      "effective_time": "2021-04-30T03:30:56Z",
      "enterprise_project_id": null,
      "enterprise_project_scope": 0,
      "expire_time": "2021-05-31T15:59:59Z",
      "free_resources": [
        {
          "amount": "100",
          "free_resource_id": "d4463497-991b-439d-9ab6-23f9ed197fe9",
          "measure_id": 34,
          "original_amount": "100",
          "usage_type_name": "时长"
        }
      ],
      "order_id": "CS21043011259RWXXTA",
      "order_instance_id": "01154-228300268-0",
      "product_id": "90301-296014-0--0",
      "product_name": "华为云WeLink",
      "quota_reuse_mode": 2,
      "region_code": "cn-north-7",
      "service_type_code": "hws.service.type.cpts",
      "source_type": 0,
      "status": 1
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
