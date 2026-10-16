# ListRacks

查询机柜列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/racks`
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
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --sort_dir.[N]
    optional    array<string>    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key.[N]
    optional    array<string>    query    排序字段
```

## 请求示例

1. 执行 `hcloud CloudPond ListRacks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListRacks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListRacks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1
  },
  "racks": [
    {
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
        "size": "600mm*1200mm*2000mm"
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
