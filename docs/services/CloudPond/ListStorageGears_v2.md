# ListStorageGears

该接口仅返回支持的存储计费档位，实际可购买的存储容量单独定义。

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/storage-gears`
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

1. 执行 `hcloud CloudPond ListStorageGears/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListStorageGears/v2 --skeleton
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
hcloud CloudPond ListStorageGears/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  storage_gears
    array    支持的存储档位列表
  storage_gears.gear
    integer    存储阶梯值, 如：35TB
  storage_gears.id
    string    存储档位ID
  storage_gears.product_info
    string    -
  storage_gears.product_info.cloud_service_type
    string    云服务类型
  storage_gears.product_info.resource_spec_code
    string    资源编码
  storage_gears.product_info.resource_type
    string    资源类型
  storage_gears.sale_cycles
    array    -
  storage_gears.sale_cycles.pay_mode
    string    -
  storage_gears.sale_cycles.period_num
    integer    周期数量
  storage_gears.sale_cycles.period_type
    string    -
  storage_gears.storage_type
    string    存储类型. SAS:高IO,SSD:超高IO [VS_SMALL_CAP,VS_MEDIUM_CAP,VS_LARGE_CAP 视图存储](tag:cmcc)
  storage_gears.zone_code
    string    部署地区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "storage_gears": [
    {
      "gear": 0,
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
      "storage_type": "string",
      "zone_code": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
