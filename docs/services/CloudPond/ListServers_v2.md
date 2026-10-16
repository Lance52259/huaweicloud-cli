# ListServers

查询服务器列表。
[- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:edgeSite:listServers](tag:hws)

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/servers`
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
    optional    array<string>    query    根据服务器状态查询，支持多值查询
```

## 请求示例

1. 执行 `hcloud CloudPond ListServers/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListServers/v2 --skeleton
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
hcloud CloudPond ListServers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前页数量。
  page_info.next_marker
    string    下一页标识。
  servers
    array    服务器列表
  servers.created_at
    string    创建时间
  servers.domain_id
    string    账号ID
  servers.edge_site_id
    string    站点ID
  servers.id
    string    资源ID
  servers.location
    string    -
  servers.location.rack_id
    string    机柜ID
  servers.location.start_index
    integer    起始U位
  servers.location.unit
    integer    U位数
  servers.market_options
    string    -
  servers.market_options.charge_mode
    string    -
  servers.market_options.prepaid_options
    string    -
  servers.market_options.prepaid_options.order_id
    string    订单ID
  servers.market_options.prepaid_options.pay_mode
    string    -
  servers.market_options.prepaid_options.product_id
    string    产品ID
  servers.market_options.strategies
    array    销售策略列表
  servers.market_options.strategies.effect
    string    -
  servers.market_options.strategies.scene
    string    -
  servers.market_options.strategies.status
    string    -
  servers.name
    string    名称
  servers.offering_id
    string    商品ID
  servers.spec
    string    -
  servers.spec.cpu_architecture
    string    CPU架构
  servers.spec.cpu_name
    string    名称
  servers.spec.flavor_type
    string    服务器发放的资源规格类型
  servers.spec.id
    string    服务器规格ID
  servers.spec.memory
    integer    可用内存大小。单位：GB
  servers.spec.name
    string    服务器规格名称。
  servers.spec.performance_type
    string    服务器规格分类。如通用计算型/云桌面型/网关型等。
  servers.spec.power
    integer    服务器功率（单位：w）
  servers.spec.server_type
    string    -
  servers.spec.storage_capacity
    integer    可用存储容量。单位：TiB
  servers.spec.unit
    integer    设备高度。U位数
  servers.spec.vcpus
    integer    可用虚拟CPU核数
  servers.status
    string    -
  servers.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "servers": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
