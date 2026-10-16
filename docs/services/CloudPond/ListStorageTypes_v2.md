# ListStorageTypes

查询支持的存储类型列表，包括步长等信息

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/storage-types`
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
  --name
    optional    string    query    存储类型名称
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

1. 执行 `hcloud CloudPond ListStorageTypes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListStorageTypes/v2 --skeleton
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
    "name": "value",
    "zone_code": "value"
  }
}
```

```bash
hcloud CloudPond ListStorageTypes/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  storage_types
    array    存储类型列表
  storage_types.expand_capacity_step
    integer    步长，为0时仅可购买gears中的容量
  storage_types.id
    string    存储类型id，uuid
  storage_types.name
    string    售卖存储类型
  storage_types.supported_capacities
    array    固定购买容量，为空时直接按步长购买
  storage_types.zone_code
    string    地区编码，表示允许在这个国家购买部署
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  },
  "storage_types": [
    {
      "expand_capacity_step": 0,
      "id": "string",
      "name": "string",
      "supported_capacities": [
        0
      ],
      "zone_code": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
