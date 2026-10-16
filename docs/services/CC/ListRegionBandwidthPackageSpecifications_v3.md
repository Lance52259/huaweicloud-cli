# ListRegionBandwidthPackageSpecifications

查询区域互通类型的带宽包规格列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/region-specifications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "local_region_id": "value",
    "marker": "value",
    "remote_region_id": "value"
  }
}
```

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
