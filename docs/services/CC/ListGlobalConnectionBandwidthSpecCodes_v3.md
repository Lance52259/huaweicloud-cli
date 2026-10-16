# ListGlobalConnectionBandwidthSpecCodes

查询线路规格列表。租户白名单控制，默认为空。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/spec-codes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --id.[N]
    optional    array<string>    query    根据ID查询，可查询多个ID。
  --level.[N]
    optional    array<string>    query    带宽等级：
    - Pt: 铂金
    - Au: 金
    - Ag: 银
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --local_area
    optional    string    query    线路规格本端接入点编码信息。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --remote_area
    optional    string    query    线路规格远端接入点编码信息。
```

## 请求示例

1. 执行 `hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "id.[N]": [
      "value1"
    ],
    "level.[N]": [
      "value1"
    ],
    "limit": 1,
    "local_area": "value",
    "marker": "value",
    "remote_area": "value"
  }
}
```

```bash
hcloud CC ListGlobalConnectionBandwidthSpecCodes/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  "request_id": "61126320a1802d5c6444f9d2d76526c2",
  "spec_codes": [
    {
      "created_at": "2024-01-24T08:26:41.914Z",
      "id": "5c2d5343-cde2-4a41-83ae-56b7f44d73b5",
      "level": "Ag",
      "local_area": "site-abc",
      "name_en": "DirectionalBandwidth",
      "name_zh": "DirectionalBandwidth",
      "remote_area": "site-def",
      "size": 2,
      "sku": "abc_def_ext_ag",
      "updated_at": "2024-01-24T08:26:41.914Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
