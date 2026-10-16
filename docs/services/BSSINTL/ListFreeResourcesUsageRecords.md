# ListFreeResourcesUsageRecords

客户在自建平台查询资源包使用明细。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/bills/customer-bills/free-resources-usage-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --deduct_time_begin
    required    string    query    资源抵扣的起始时间。东八区时间，格式为YYYY-MM-DD。
  --deduct_time_end
    required    string    query    资源抵扣的结束时间。东八区时间，格式为YYYY-MM-DD。  说明： 抵扣结束时间-抵扣起始时间<=90天。
  --free_resource_id
    optional    string    query    资源项ID，一个资源包中会含有多个资源项，一个使用量类型对应一个资源项。资源项ID来自查询资源包列表接口的响应。 此参数不携带或携带值为空时，不作为筛选条件。
  --limit
    optional    integer    query    每次查询的数量限制。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --product_id
    optional    string    query    产品ID，即资源包ID。 此参数不携带或携带值为空时，不作为筛选条件。
  --resource_type_code
    optional    string    query    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用查询资源类型列表接口获取。 此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSSINTL ListFreeResourcesUsageRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListFreeResourcesUsageRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "deduct_time_begin": "value",
    "deduct_time_end": "value",
    "free_resource_id": "value",
    "limit": 1,
    "offset": 1,
    "product_id": "value",
    "resource_type_code": "value"
  }
}
```

```bash
hcloud BSSINTL ListFreeResourcesUsageRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  free_resource_records.[N].deduct_time
    string    资源抵扣时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如"2021-10-13T10:01:49Z"。
  free_resource_records.[N].free_resource_id
    string    资源项ID，一个资源包中会含有多个资源项，一个使用量类型对应一个资源项。
  free_resource_records.[N].resource_id
    string    资源ID。
  free_resource_records.[N].resource_type_code
    string    资源类型编码。例如ECS的VM为“hws.resource.type.vm”。
  free_resource_records.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  free_resource_records.[N].resource_tag
    string    资源标签。
  free_resource_records.[N].product_id
    string    产品ID，即资源包ID。
  free_resource_records.[N].product_name
    string    产品名称，即资源包名称。
  free_resource_records.[N].usage_type_code
    string    使用量类型。
  free_resource_records.[N].available_amount
    string    资源抵扣前余量。
  free_resource_records.[N].remaining_amount
    string    资源抵扣后余量。
  free_resource_records.[N].used_amount
    string    抵扣量。
  free_resource_records.[N].measure_id
    integer    度量单位，免费资源套餐额度度量单位。您可以调用查询度量单位列表接口获取。
  free_resource_records.[N].effective_time
    string    资源使用的开始时间，UTC时间。
  free_resource_records.[N].expire_time
    string    资源使用的结束时间，UTC时间。
  total_count
    integer    满足条件的总个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "free_resource_records": [
    {
      "available_amount": "10190",
      "deduct_time": "2021-10-19T08:04:25Z",
      "effective_time": "2021-10-13T10:01:49Z",
      "expire_time": "2021-10-13T11:00:00Z",
      "free_resource_id": "43248428-8409-47cd-b115-6a5872e2200b",
      "measure_id": 10,
      "product_id": "90301-247012-0--0",
      "product_name": "OBS存储包 10TB 包月 北京7",
      "remaining_amount": "10140",
      "resource_id": "resourceInstanceId_north1_obs_10120001112",
      "resource_tag": "--",
      "resource_type_code": "",
      "usage_type_code": "",
      "used_amount": "50"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
