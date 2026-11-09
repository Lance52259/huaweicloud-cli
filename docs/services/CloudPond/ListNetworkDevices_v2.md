# ListNetworkDevices

查询网络设备列表。
[- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:edgeSite:listNetworkDevices](tag:hws)

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/network-devices`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --edge_site_id
    optional    string    query    边缘小站ID
  --id
    optional    array    query    根据ID过滤，支持多值查询，查询条件格式：id=xxx&id=xxx。
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --status
    optional    array    query    根据网络设备状态查询，支持多值查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListNetworkDevices/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListNetworkDevices/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudPond ListNetworkDevices/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network_devices.[N].id
    string    网络设备资源ID
  network_devices.[N].domain_id
    string    账号ID
  network_devices.[N].edge_site_id
    string    站点ID
  network_devices.[N].name
    string    名称
  network_devices.[N].status
    string    - PENDING_PAYMENT：待支付
    - DELIVERING：交付中
    - USING：使用中
  network_devices.[N].offering_id
    string    商品ID
  network_devices.[N].spec.id
    string    网络设备规格ID
  network_devices.[N].spec.name
    string    网络设备规格名称。
  network_devices.[N].spec.power
    integer    设备功率。单位：w
  network_devices.[N].spec.unit
    integer    设备高度。U位数。
  network_devices.[N].spec.performance_type
    string    用途
  network_devices.[N].market_options.charge_mode
    string    计费模式。
    - prepaid：包周期
  network_devices.[N].market_options.prepaid_options.order_id
    string    订单ID
  network_devices.[N].market_options.prepaid_options.product_id
    string    产品ID
  network_devices.[N].market_options.prepaid_options.pay_mode
    string    包周期付款类型
    - FULL: 全预付
    - HALF：半预付
    - PAID_BY_YEAR：按年付费
    - ZERO_PAID_BY_YEAR：零预付-按年
  network_devices.[N].market_options.strategies.[N].status
    string    运维状态说明：
    - FREEZE - 已冻结
  network_devices.[N].market_options.strategies.[N].scene
    string    资源运营状态场景：
    ARREAR：欠费场景
    POLICE：公安场景
    ILLEGAL：违规场景
    VERIFY：客户未实名认证冻结场景
  network_devices.[N].market_options.strategies.[N].effect
    string    资源运营功能：
    DELETABLE：可删除
    UNDELETABLE：不可删除
  network_devices.[N].product_info.cloud_service_type
    string    云服务类型
  network_devices.[N].product_info.resource_type
    string    资源类型
  network_devices.[N].product_info.resource_spec_code
    string    资源编码
  network_devices.[N].location
    string    -
  network_devices.[N].location.rack_id
    string    机柜ID
  network_devices.[N].location.start_index
    integer    起始U位
  network_devices.[N].location.unit
    integer    U位数
  network_devices.[N].created_at
    string    创建时间
  network_devices.[N].updated_at
    string    更新时间
  page_info.next_marker
    string    下一页标识。
  page_info.current_count
    integer    当前页数量。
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
