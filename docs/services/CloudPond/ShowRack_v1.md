# ShowRack

查询机柜详情。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/racks/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --id
    required    string    path    机柜ID
```

## 请求示例

```bash
hcloud CloudPond ShowRack/v1 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rack.id
    string    机柜ID
  rack.name
    string    机柜名称
  rack.edge_site_id
    string    边缘小站ID
  rack.rack_category_id
    string    机柜目录ID
  rack.rack_type
    string    机柜类型
  rack.status
    string    机柜状态。
    - CREATING：创建中
    - AVAILABLE：可用
    - EXPANDING：扩容中
    - PENDING_PAYMENT: 待支付
  rack.storage_assigned_size
    integer    已分配存储容量
  rack.description
    string    机柜描述
  rack.rack_sn_no
    string    机柜SN号
  rack.rack_location_no
    string    机柜位置号
  rack.created_at
    string    创建时间
  rack.updated_at
    string    更新时间
  rack.effected_at
    string    生效时间
  rack.market_options.charge_mode
    string    计费模式。
    - prepaid：包周期
  rack.market_options.prepaid_options.order_id
    string    订单ID
  rack.market_options.prepaid_options.product_id
    string    产品ID
  rack.market_options.prepaid_options.pay_mode
    string    包周期付款类型
    - FULL: 全预付
    - HALF：半预付
  rack.market_options.strategies.[N].status
    string    运维状态说明：
    - FREEZE - 已冻结
  rack.market_options.strategies.[N].scene
    string    资源运营状态场景：
    ARREAR：欠费场景；
    POLICE：公安场景。
    ILLEGAL：违规场景。
    VERIFY：客户未实名认证冻结场景。
  rack.market_options.strategies.[N].effect
    string    资源运营功能：
    DELETABLE：可删除
    UNDELETABLE：不可删除
  rack.compute_unit.[N].flavor_type
    string    算力规格类型，如C6
  rack.compute_unit.[N].count
    integer    计算单元设备数
  rack.storage_unit.storage_type
    string    存储类型。
    - SAS：高IO
    - SSD：超高IO
    - SAS_SD：高IO(软件定义型专用)
    - SSD_SD：超高IO(软件定义型专用)
    - SAS_ARM：高IO（鲲鹏）
    - SSD_ARM：超高IO（鲲鹏）
    [- VS_SMALL_CAP：视图存储-小容量型](tag:cmcc)
    [- VS_MEDIUM_CAP：视图存储-中容量型](tag:cmcc)
    [- VS_LARGE_CAP：视图存储-大容量型](tag:cmcc)
    [- VS_SMALL_CAP：边缘对象存储-小容量型](tag:hws)
    [- VS_MEDIUM_CAP：边缘对象存储-中容量型](tag:hws)
    [- VS_LARGE_CAP：边缘对象存储-大容量型](tag:hws)
    [- CBR_STANDARD_SMALL_CAP:云备份(基础版)-小容量型](tag:hws)
    [- CBR_STANDARD_MEDIUM_CAP:云备份(基础版)-中容量型](tag:hws)
    [- CBR_STANDARD_LARGE_CAP:云备份(基础版)-大容量型](tag:hws)
    [- CBR_PROFESSIONAL_SMALL_CAP:云备份(专业版)-小容量型](tag:hws)
    [- CBR_PROFESSIONAL_MEDIUM_CAP:云备份(专业版)-中容量型](tag:hws)
    [- CBR_PROFESSIONAL_LARGE_CAP:云备份(专业版)-大容量型](tag:hws)
  rack.storage_unit.capacity
    integer    存储池大小，单位：TB。
  rack.storage_unit.gears.[N]
    array<integer>    存储池销售档位
  rack.storage_unit.flavor_type
    string    规格类型。例如：highio-4T
  rack.storage_unit.count
    integer    存储节点台数。
  rack.rack_info.power
    integer    机柜功率，单位：w
  rack.rack_info.size
    string    机柜尺寸，如100\*200\*200，单位：cm
  rack.rack_info.has_lock
    boolean    是否有机柜锁。
  rack.product_info.cloud_service_type
    string    云服务类型
  rack.product_info.resource_type
    string    资源类型
  rack.product_info.resource_spec_code
    string    资源编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rack": {
    "compute_unit": [
      {
        "count": 4,
        "flavor_type": "C6"
      },
      {
        "count": 1,
        "flavor_type": "Pi2"
      }
    ],
    "created_at": "2022-01-18T02:56:02.759098Z",
    "description": null,
    "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
    "effected_at": "2022-01-19T02:59:25Z",
    "id": "fe89570e-da65-4a4d-a64b-03231257dd96",
    "market_options": {
      "charge_mode": "prepaid",
      "prepaid_options": {
        "order_id": "CS2201181056V3SK6",
        "pay_mode": "FULL",
        "product_id": "OFFI645544463633592326"
      }
    },
    "name": "basic-absuv",
    "rack_category_id": "47ac059f-5df3-422b-b08a-eabba8c01980",
    "rack_info": {
      "has_lock": true,
      "power": 6000,
      "size": "600mm*1200mm*2000mm（宽*深*高）"
    },
    "rack_location_no": "rack_location_no",
    "rack_sn_no": "rack_sn_no",
    "rack_type": "BASIC",
    "status": "AVAILABLE",
    "storage_assigned_size": 36,
    "storage_unit": {
      "capacity": 144,
      "count": 1,
      "flavor_type": "string",
      "gears": [
        36,
        72,
        108,
        144
      ],
      "storage_type": "SAS"
    },
    "updated_at": "2022-01-18T02:59:56.559151Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
