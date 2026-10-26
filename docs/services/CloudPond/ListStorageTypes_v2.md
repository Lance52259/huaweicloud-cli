# ListStorageTypes

查询支持的存储类型列表，包括步长等信息

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/storage-types`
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
  --name
    optional    string    query    存储类型名称
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudPond ListStorageTypes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListStorageTypes/v2 --skeleton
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
    "name": "value",
    "zone_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudPond ListStorageTypes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
