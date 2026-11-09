# ListServerOfferings

查询服务器销售商品列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/server-offerings`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --pay_mode
    optional    array    query    付费模式
  --period_num
    optional    array    query    购买时长
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListServerOfferings/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListServerOfferings/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "pay_mode": [
      "value1"
    ],
    "period_num": [
      "value1"
    ],
    "zone_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudPond ListServerOfferings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offerings.[N].id
    string    服务器销售商品id
  offerings.[N].zone_code
    string    地区编码，表示允许在这个地区购买部署
  offerings.[N].scene_code
    string    销售场景编码
  offerings.[N].status
    string    商品状态说明：
      - TESTING - 测试
      - ONSALE - 在售
      - SUSPENDED - 已停售
      - RETIREMENT - 产品退出
  offerings.[N].spec.id
    string    服务器规格ID
  offerings.[N].spec.name
    string    服务器规格名称。
  offerings.[N].spec.server_type
    string    服务器类型。
    COMPUTE: 计算服务器
    NETWORK: 网络服务器
    BLOCK_STORAGE: 硬盘存储服务器
  offerings.[N].spec.flavor_type
    string    服务器发放的资源规格类型
  offerings.[N].spec.performance_type
    string    服务器规格分类。如通用计算型/云桌面型/网关型等。
  offerings.[N].spec.power
    integer    服务器功率（单位：w）
  offerings.[N].spec.unit
    integer    设备高度。U位数
  offerings.[N].spec.vcpus
    integer    可用虚拟CPU核数
  offerings.[N].spec.memory
    integer    可用内存大小。单位：GB
  offerings.[N].spec.storage_capacity
    integer    可用存储容量。单位：TiB
  offerings.[N].spec.cpu_name
    string    名称
  offerings.[N].spec.cpu_architecture
    string    CPU架构
  offerings.[N].product_info.cloud_service_type
    string    云服务类型
  offerings.[N].product_info.resource_type
    string    资源类型
  offerings.[N].product_info.resource_spec_code
    string    资源编码
  offerings.[N].sale_cycles.[N].pay_mode
    string    包周期付款类型
    - FULL: 全预付
    - HALF：半预付
    - PAID_BY_YEAR：按年付费
    - ZERO_PAID_BY_YEAR：零预付-按年
  offerings.[N].sale_cycles.[N].period_type
    string    包周期类型
    - year：包年
  offerings.[N].sale_cycles.[N].period_num
    integer    周期数量
  page_info.next_marker
    string    下一页标识。
  page_info.current_count
    integer    当前页数量。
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
