# ListShareBandwidthTypes

查询指定租户下的共享带宽类型列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/share-bandwidth-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_type
    optional    string    query    带宽支持类型
  --fields
    optional    array<string>    query    形式为\"fields=id&fields=bandwidth_type&...\"，支持字段：id/bandwidth_type/name_en/name_zh/created_at/update_at/public_border_group/description
  --id
    optional    string    query    支持带宽类型的id
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页
  --name_en
    optional    string    query    带宽类型英文表述
  --name_zh
    optional    string    query    带宽类型中文表述
  --offset
    optional    integer    query    分页查询起始的资源序号
  --public_border_group
    optional    string    query    带宽类型所处位置，中心站点or边缘站点
  --sort_dir
    optional    string    query    排序方向
     取值范围：asc、desc
  --sort_key
    optional    string    query    排序，形式为"sort_key=id&sort_dir=asc"
     支持字段：id/bandwidth_type/public_border_group
```

## 请求示例

1. 执行 `hcloud EIP ListShareBandwidthTypes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListShareBandwidthTypes/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bandwidth_type": "value",
    "fields": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name_en": "value",
    "name_zh": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud EIP ListShareBandwidthTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  share_bandwidth_types.[N].id
    string    支持带宽类型的id
  share_bandwidth_types.[N].bandwidth_type
    string    带宽类型
  share_bandwidth_types.[N].public_border_group
    string    中心站点or边缘站点，默认展示
  share_bandwidth_types.[N].created_at
    string    创建时间
  share_bandwidth_types.[N].updated_at
    string    更新时间
  share_bandwidth_types.[N].name_en
    string    带宽类型的英文表述
  share_bandwidth_types.[N].name_zh
    string    带宽类型的中文表述
  share_bandwidth_types.[N].description
    string    带宽类型描述信息
  request_id
    string    本次请求的编号
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "1b478471-eaf1-4a71-9c77-edba89f62016"
  },
  "request_id": "07f05e3d-b688-43f8-bda2-e9d10d2352e9",
  "share_bandwidth_types": [
    {
      "bandwidth_type": "share",
      "created_at": "2021-09-29T04:19:22Z",
      "description": null,
      "id": "1b478471-eaf1-4a71-9c77-edba89f62016",
      "name_en": "share_bandwidth_type",
      "name_zh": "中心带宽类型",
      "public_border_group": "center",
      "updated_at": "2021-09-29T04:19:22Z"
    },
    {
      "bandwidth_type": "edgeshare",
      "created_at": "2021-09-29T04:19:22Z",
      "description": null,
      "id": "2bbb2990-e908-46a7-b664-03d3084af032",
      "name_en": "edge_share_bandwidth_type",
      "name_zh": "边缘带宽类型",
      "public_border_group": "az1",
      "updated_at": "2021-09-29T04:19:22Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
