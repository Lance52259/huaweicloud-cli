# ListGlobalConnectionBandwidthSites

查询站点列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/sites`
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

1. 执行 `hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --skeleton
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
    "limit": 1,
    "marker": "value",
    "name_cn": "value",
    "name_en": "value",
    "site_code": "value",
    "site_type": "value"
  }
}
```

```bash
hcloud CC ListGlobalConnectionBandwidthSites/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
