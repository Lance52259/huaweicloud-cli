# ShowServer

查询服务器详情。
[- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:edgeSite:getServer](tag:hws)

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/servers/{{server_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --server_id
    required    string    path    服务器ID
```

## 请求示例

```bash
hcloud CloudPond ShowServer/v2 --cli-profile=profileName --domain_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server
    string    -
  server.created_at
    string    创建时间
  server.domain_id
    string    账号ID
  server.edge_site_id
    string    站点ID
  server.id
    string    资源ID
  server.location
    string    -
  server.location.rack_id
    string    机柜ID
  server.location.start_index
    integer    起始U位
  server.location.unit
    integer    U位数
  server.market_options
    string    -
  server.market_options.charge_mode
    string    -
  server.market_options.prepaid_options
    string    -
  server.market_options.prepaid_options.order_id
    string    订单ID
  server.market_options.prepaid_options.pay_mode
    string    -
  server.market_options.prepaid_options.product_id
    string    产品ID
  server.market_options.strategies
    array    销售策略列表
  server.market_options.strategies.effect
    string    -
  server.market_options.strategies.scene
    string    -
  server.market_options.strategies.status
    string    -
  server.name
    string    名称
  server.offering_id
    string    商品ID
  server.spec
    string    -
  server.spec.cpu_architecture
    string    CPU架构
  server.spec.cpu_name
    string    名称
  server.spec.flavor_type
    string    服务器发放的资源规格类型
  server.spec.id
    string    服务器规格ID
  server.spec.memory
    integer    可用内存大小。单位：GB
  server.spec.name
    string    服务器规格名称。
  server.spec.performance_type
    string    服务器规格分类。如通用计算型/云桌面型/网关型等。
  server.spec.power
    integer    服务器功率（单位：w）
  server.spec.server_type
    string    -
  server.spec.storage_capacity
    integer    可用存储容量。单位：TiB
  server.spec.unit
    integer    设备高度。U位数
  server.spec.vcpus
    integer    可用虚拟CPU核数
  server.status
    string    -
  server.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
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
    "spec": {
      "cpu_architecture": "string",
      "cpu_name": "string",
      "flavor_type": "string",
      "id": "string",
      "memory": 0,
      "name": "string",
      "performance_type": "string",
      "power": 0,
      "server_type": "COMPUTE",
      "storage_capacity": 0,
      "unit": 0,
      "vcpus": 0
    },
    "status": "PENDING_PAYMENT",
    "updated_at": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
