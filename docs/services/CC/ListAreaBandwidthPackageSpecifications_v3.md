# ListAreaBandwidthPackageSpecifications

查询大区互通类型的带宽包资源规格列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/bandwidth-packages/area-specifications`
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
  --local_area_id.[N]
    optional    array<string>    query    根据本端大区ID过滤带宽包资源规格列表。
  --offset
    optional    integer    query    （索引位置，偏移量）， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数（action为count时无此参数） 从第一条数据偏移offset条数据后开始查询，如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数。
  --remote_area_id.[N]
    optional    array<string>    query    根据对端大区ID过滤带宽包资源规格列表。
```

## 请求示例

1. 执行 `hcloud CC ListAreaBandwidthPackageSpecifications/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListAreaBandwidthPackageSpecifications/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "local_area_id.[N]": [
      "value1"
    ],
    "offset": 1,
    "remote_area_id.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListAreaBandwidthPackageSpecifications/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_specifications": [
    {
      "id": "XXX",
      "local_area_id": "area-abc",
      "remote_area_id": "area-abc",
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
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
