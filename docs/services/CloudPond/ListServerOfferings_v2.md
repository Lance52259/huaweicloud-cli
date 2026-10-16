# ListServerOfferings

查询服务器销售商品列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/server-offerings`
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
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

1. 执行 `hcloud CloudPond ListServerOfferings/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListServerOfferings/v2 --skeleton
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
    "zone_code": "value"
  }
}
```

```bash
hcloud CloudPond ListServerOfferings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offerings
    array    商品列表
  offerings.id
    string    服务器销售商品id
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
  offerings.spec.cpu_architecture
    string    CPU架构
  offerings.spec.cpu_name
    string    名称
  offerings.spec.flavor_type
    string    服务器发放的资源规格类型
  offerings.spec.id
    string    服务器规格ID
  offerings.spec.memory
    integer    可用内存大小。单位：GB
  offerings.spec.name
    string    服务器规格名称。
  offerings.spec.performance_type
    string    服务器规格分类。如通用计算型/云桌面型/网关型等。
  offerings.spec.power
    integer    服务器功率（单位：w）
  offerings.spec.server_type
    string    -
  offerings.spec.storage_capacity
    integer    可用存储容量。单位：TiB
  offerings.spec.unit
    integer    设备高度。U位数
  offerings.spec.vcpus
    integer    可用虚拟CPU核数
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
