# ShowNetworkDevice

查询网络设备详情。
[- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:edgeSite:getNetworkDevice](tag:hws)

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/network-devices/{{network_device_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --network_device_id
    required    string    path    网络设备ID
```

## 请求示例

```bash
hcloud CloudPond ShowNetworkDevice/v2 --cli-profile=profileName --domain_id=value --network_device_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network_device
    string    -
  network_device.created_at
    string    创建时间
  network_device.domain_id
    string    账号ID
  network_device.edge_site_id
    string    站点ID
  network_device.id
    string    网络设备资源ID
  network_device.location
    string    -
  network_device.location.rack_id
    string    机柜ID
  network_device.location.start_index
    integer    起始U位
  network_device.location.unit
    integer    U位数
  network_device.market_options
    string    -
  network_device.market_options.charge_mode
    string    -
  network_device.market_options.prepaid_options
    string    -
  network_device.market_options.prepaid_options.order_id
    string    订单ID
  network_device.market_options.prepaid_options.pay_mode
    string    -
  network_device.market_options.prepaid_options.product_id
    string    产品ID
  network_device.market_options.strategies
    array    销售策略列表
  network_device.market_options.strategies.effect
    string    -
  network_device.market_options.strategies.scene
    string    -
  network_device.market_options.strategies.status
    string    -
  network_device.name
    string    名称
  network_device.offering_id
    string    商品ID
  network_device.product_info
    string    -
  network_device.product_info.cloud_service_type
    string    云服务类型
  network_device.product_info.resource_spec_code
    string    资源编码
  network_device.product_info.resource_type
    string    资源类型
  network_device.spec
    string    -
  network_device.spec.id
    string    网络设备规格ID
  network_device.spec.name
    string    网络设备规格名称。
  network_device.spec.performance_type
    string    用途
  network_device.spec.power
    integer    设备功率。单位：w
  network_device.spec.unit
    integer    设备高度。U位数。
  network_device.status
    string    -
  network_device.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_device": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
