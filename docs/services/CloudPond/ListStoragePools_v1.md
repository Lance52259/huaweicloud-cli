# ListStoragePools

查询存储池列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/storage-pools`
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
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --sort_dir
    optional    array    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key
    optional    array    query    排序字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListStoragePools/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListStoragePools/v1 --skeleton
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
    "limit": 1,
    "marker": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudPond ListStoragePools/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_pools.[N].id
    string    机柜ID
  storage_pools.[N].name
    string    存储池名称
  storage_pools.[N].edge_site_id
    string    边缘小站ID
  storage_pools.[N].storage_type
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
  storage_pools.[N].status
    string    存储池状态。
    - CREATING：创建中
    - AVAILABLE：可用
    - EXPANDING：扩容中
    - PENDING_PAYMENT：待支付
    - FROZEN：已冻结
  storage_pools.[N].assigned_size
    integer    存储池大小。
    当前购买的存储容量。
  storage_pools.[N].resource_spec_code
    string    资源规格编码
  storage_pools.[N].product_info.cloud_service_type
    string    云服务类型
  storage_pools.[N].product_info.resource_type
    string    资源类型
  storage_pools.[N].product_info.resource_spec_code
    string    资源编码
  storage_pools.[N].capacity
    integer    总容量
  storage_pools.[N].market_options.charge_mode
    string    计费模式。
    - prepaid：包周期
  storage_pools.[N].market_options.prepaid_options.order_id
    string    订单ID
  storage_pools.[N].market_options.prepaid_options.product_id
    string    产品ID
  storage_pools.[N].market_options.prepaid_options.pay_mode
    string    包周期付款类型
    - FULL: 全预付
    - HALF：半预付
  storage_pools.[N].market_options.strategies.[N].status
    string    运维状态说明：
    - FREEZE - 已冻结
  storage_pools.[N].market_options.strategies.[N].scene
    string    资源运营状态场景：
    ARREAR：欠费场景；
    POLICE：公安场景。
    ILLEGAL：违规场景。
    VERIFY：客户未实名认证冻结场景。
  storage_pools.[N].market_options.strategies.[N].effect
    string    资源运营功能：
    DELETABLE：可删除
    UNDELETABLE：不可删除
  storage_pools.[N].created_at
    string    创建时间
  storage_pools.[N].updated_at
    string    更新时间
  storage_pools.[N].effected_at
    string    生效时间
  page_info.next_marker
    string    下一页标识。
  page_info.current_count
    integer    当前页数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1
  },
  "storage_pools": [
    {
      "assigned_size": 36,
      "capacity": 144,
      "created_at": "2022-01-18T02:56:02.76091Z",
      "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
      "effected_at": "2022-01-19T02:59:25Z",
      "id": "d70a8f73-edef-4b71-beb3-7dbc22f0365e",
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "CS2201181056V3SK6",
          "pay_mode": "FULL",
          "product_id": "OFFI644832402269233154"
        }
      },
      "name": "SAS-ojoiv",
      "resource_spec_code": "ies.blockstorage.gear1",
      "status": "AVAILABLE",
      "storage_type": "SAS",
      "updated_at": "2022-01-18T02:59:56.5601Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
