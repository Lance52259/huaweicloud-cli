# ListNetworkDevices

查询网络设备列表。
[- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:edgeSite:listNetworkDevices](tag:hws)

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/network-devices`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --edge_site_id
    optional    string    query    边缘小站ID
  --id.[N]
    optional    array<string>    query    根据ID过滤，支持多值查询，查询条件格式：id=xxx&id=xxx。
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --status.[N]
    optional    array<string>    query    根据网络设备状态查询，支持多值查询
```

## 请求示例

1. 执行 `hcloud CloudPond ListNetworkDevices/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListNetworkDevices/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListNetworkDevices/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network_devices
    array    网络设备列表
  network_devices.created_at
    string    创建时间
  network_devices.domain_id
    string    账号ID
  network_devices.edge_site_id
    string    站点ID
  network_devices.id
    string    网络设备资源ID
  network_devices.location
    string    -
  network_devices.location.rack_id
    string    机柜ID
  network_devices.location.start_index
    integer    起始U位
  network_devices.location.unit
    integer    U位数
  network_devices.market_options
    string    -
  network_devices.market_options.charge_mode
    string    -
  network_devices.market_options.prepaid_options
    string    -
  network_devices.market_options.prepaid_options.order_id
    string    订单ID
  network_devices.market_options.prepaid_options.pay_mode
    string    -
  network_devices.market_options.prepaid_options.product_id
    string    产品ID
  network_devices.market_options.strategies
    array    销售策略列表
  network_devices.market_options.strategies.effect
    string    -
  network_devices.market_options.strategies.scene
    string    -
  network_devices.market_options.strategies.status
    string    -
  network_devices.name
    string    名称
  network_devices.offering_id
    string    商品ID
  network_devices.product_info
    string    -
  network_devices.product_info.cloud_service_type
    string    云服务类型
  network_devices.product_info.resource_spec_code
    string    资源编码
  network_devices.product_info.resource_type
    string    资源类型
  network_devices.spec
    string    -
  network_devices.spec.id
    string    网络设备规格ID
  network_devices.spec.name
    string    网络设备规格名称。
  network_devices.spec.performance_type
    string    用途
  network_devices.spec.power
    integer    设备功率。单位：w
  network_devices.spec.unit
    integer    设备高度。U位数。
  network_devices.status
    string    -
  network_devices.updated_at
    string    更新时间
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
  "network_devices": [
    {
      "created_at": "string",
      "domain_id": "string",
      "edge_site_id": "string",
      "id": "string",
      "location": {
        "rack_id": "string",
        "start_index": 0,
        "unit": 0
      },
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "string",
          "pay_mode": "FULL",
          "product_id": "string"
        },
        "strategies": [
          {
            "effect": "UNDELETABLE",
            "scene": "ARREAR",
            "status": "FREEZE"
          }
        ]
      },
      "name": "string",
      "offering_id": "string",
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "spec": {
        "id": "string",
        "name": "string",
        "performance_type": "string",
        "power": 0,
        "unit": 0
      },
      "status": "PENDING_PAYMENT",
      "updated_at": "string"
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
