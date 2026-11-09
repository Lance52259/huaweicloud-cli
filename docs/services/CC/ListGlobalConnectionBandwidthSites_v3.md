# ListGlobalConnectionBandwidthSites

查询站点列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/sites`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name_cn
    optional    string    query    站点信息自定义中文名称。
  --name_en
    optional    string    query    站点信息自定义英文名称。
  --site_code
    optional    string    query    站点编码。
  --site_type
    optional    string    query    站点类型：
    - Area: 大区
    - SubArea: 区域
    - Region: 城域
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name_cn": "value",
    "name_en": "value",
    "site_code": "value",
    "site_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  site_infos.[N]
    array<string>    站点信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2",
  "site_infos": [
    {
      "created_at": "2024-01-24T08:26:41.914Z",
      "description": "description",
      "group_list": [
        {
          "description": "description",
          "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
        }
      ],
      "id": "5c2d5343-cde2-4a41-83ae-56b7f44d73b5",
      "name_cn": "站点abc",
      "name_en": "site-abc",
      "public_border_group": "center",
      "region_id": "region-abc",
      "service_list": "CC,GEIP",
      "site_code": "site-abc",
      "site_type": "Region",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
