# ListBandwidthPackageSites

查询带宽包站点列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/sites`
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
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name
    optional    string    query    根据名称模糊查询。
  --region_id
    optional    string    query    根据区域ID进行查询。
  --site_code
    optional    string    query    根据站点编码进行查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListBandwidthPackageSites/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListBandwidthPackageSites/v3 --skeleton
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
    "region_id": "value",
    "site_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListBandwidthPackageSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_package_sites": [
    {
      "created_at": "2023-09-20T08:28:28Z",
      "description": "description",
      "id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
      "name_cn": "站点abc",
      "name_en": "site-abc",
      "region_id": "region-abc",
      "site_code": "region-abc",
      "site_type": "Region",
      "updated_at": "2023-09-20T08:28:28Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
