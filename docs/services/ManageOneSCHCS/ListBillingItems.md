# ListBillingItems

查询计费项列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/billing-items`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    required    string    header    语言信息。
  --region_id
    required    string    query    地域ID。
  --display_name
    optional    string    query    计费项名称。
  --domain_id
    optional    string    query    租户ID。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围：1-1000。未传该参数时，默认返回1000条数据。
  --name
    optional    string    query    规格名称。
  --resource_type_code
    optional    string    query    云资源类型编码
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    integer    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
  --status
    optional    string    query    是否启用。
  --time_zone
    optional    string    query    时区。未传该参数，默认返回UTC时间。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListBillingItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListBillingItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "display_name": "value",
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "region_id": "value",
    "resource_type_code": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "status": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListBillingItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "billing_items": [
    {
      "cloud_infra_id": "",
      "cur_effective_time": "2025-06-26 07:00:00",
      "cur_rate_value_hour": "2.91",
      "cur_rate_value_month": "30",
      "cur_unit_id": "10",
      "description": "",
      "display_name": "IPSAN(IPSAN_SATA)",
      "id": "e32560f9-40d2-4a32-be5c-6294e9ae310a",
      "is_active": true,
      "name": "IPSAN",
      "plan_effective_time": "2025-06-26 07:00:00",
      "plan_rate_value_hour": "2.91",
      "plan_rate_value_month": "50",
      "plan_unit_id": "10",
      "region_id": "",
      "resource_type_code": "hws.resource.type.volume",
      "unit_options": [
        {
          "default": true,
          "express": "",
          "id": "10",
          "metric_id": "10",
          "unit": "GB"
        },
        {
          "default": false,
          "express": "usage/(1024*1024)",
          "id": "10000000",
          "metric_id": "10",
          "unit": "MB"
        }
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
