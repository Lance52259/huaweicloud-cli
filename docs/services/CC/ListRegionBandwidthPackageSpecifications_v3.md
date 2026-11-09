# ListRegionBandwidthPackageSpecifications

查询区域互通类型的带宽包规格列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/region-specifications`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --local_region_id
    optional    string    query    根据城域带宽包本端区域ID过滤租户城域带宽配置列表。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --remote_region_id
    optional    string    query    根据城域带宽包对端区域ID过滤租户城域带宽配置列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "local_region_id": "value",
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "remote_region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  region_specifications.[N]
    array<string>    城域带宽包实例。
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
  "region_specifications": [
    {
      "en_name": "name",
      "id": "XXX",
      "local_region_id": "region-abc",
      "name": "name",
      "remote_region_id": "region-abc",
      "spec_codes": [
        {
          "billing_mode": 1,
          "max_bandwidth": 100,
          "mim_bandwidth": 0,
          "spec_code": "bandwidth.abctoabc"
        }
      ]
    }
  ],
  "request_id": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
