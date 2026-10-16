# ListNetworkDeviceOfferings

查询网络设备商品列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/network-device-offerings`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --pay_mode.[N]
    optional    array<string>    query    付费模式
  --period_num.[N]
    optional    array<integer>    query    购买时长
  --storage_type.[N]
    optional    array<string>    query    存储类型
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

1. 执行 `hcloud CloudPond ListNetworkDeviceOfferings/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListNetworkDeviceOfferings/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "pay_mode.[N]": [
      "value1"
    ],
    "period_num.[N]": [
      "value1"
    ],
    "storage_type.[N]": [
      "value1"
    ],
    "zone_code": "value"
  }
}
```

```bash
hcloud CloudPond ListNetworkDeviceOfferings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offerings
    array    商品列表
  offerings.id
    string    网络设备商品ID
  offerings.product_info
    string    -
  offerings.product_info.cloud_service_type
    string    云服务类型
  offerings.product_info.resource_spec_code
    string    资源编码
  offerings.product_info.resource_type
    string    资源类型
  offerings.sale_cycles
    array    -
  offerings.sale_cycles.pay_mode
    string    -
  offerings.sale_cycles.period_num
    integer    周期数量
  offerings.sale_cycles.period_type
    string    -
  offerings.scene_code
    string    销售场景编码
  offerings.spec
    string    -
  offerings.spec.id
    string    网络设备规格ID
  offerings.spec.name
    string    网络设备规格名称。
  offerings.spec.performance_type
    string    用途
  offerings.spec.power
    integer    设备功率。单位：w
  offerings.spec.unit
    integer    设备高度。U位数。
  offerings.status
    string    -
  offerings.zone_code
    string    地区编码，表示允许在这个地区购买部署
  page_info
    string    -
  page_info.current_count
    integer    当前页数量。
  page_info.next_marker
    string    下一页标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offerings": [
    {
      "id": "string",
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "sale_cycles": [
        {
          "pay_mode": "FULL",
          "period_num": 0,
          "period_type": "year"
        }
      ],
      "scene_code": "string",
      "spec": {
        "id": "string",
        "name": "string",
        "performance_type": "string",
        "power": 0,
        "unit": 0
      },
      "status": "TESTING",
      "zone_code": "string"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
