# ListCloudConnectionAssociations

查询云连接关联列表。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/associations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_connection_id
    required    string    path    云连接的ID。
  --domain_id
    required    string    path    账号ID。
  --attachment_id.[N]
    optional    array<string>    query    根据云连接的连接ID过滤列表。
  --id.[N]
    optional    array<string>    query    根据ID查询，可查询多个ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name.[N]
    optional    array<string>    query    根据名称查询，可查询多个名称。
  --segment_id.[N]
    optional    array<string>    query    根据云连接的平面ID过滤列表。
  --sort_dir
    optional    string    query    指定排序是升序还是降序（asc为升序，desc为降序）。
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. 执行 `hcloud CC ListCloudConnectionAssociations/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnectionAssociations/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  },
  "query": {
    "attachment_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "segment_id.[N]": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CC ListCloudConnectionAssociations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associations": [
    {
      "attachment_id": "8beadcb2-9d39-4a69-adeb-be7b42a88f9f",
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "created_at": "2024-06-05T07:08:09.479Z",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "segment_id": "fec6b8c2-e4f7-4aa0-99f2-3f21061ee533",
      "state": "AVAILABLE",
      "updated_at": "2024-06-05T07:08:09.479Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "previous_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
