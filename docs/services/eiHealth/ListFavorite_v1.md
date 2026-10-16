# ListFavorite

获取收藏夹列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/favorites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --end_time
    optional    integer    query    查询收藏信息的结束时间，UNIX时间戳，单位毫秒，不填时默认为当前时间。
  --key_word
    optional    string    query    关键字，支持在display_info字段中内容的模糊搜索。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --resource_id
    optional    string    query    资源ID。
  --resource_type_list
    optional    array<string>    query    资源类型列表。
  --sort_dir
    optional    string    query    排序规则，目前默认时间降序。
  --sort_key
    optional    string    query    排序规则，目前默认按收藏时间降序，支持根据create_time|user_name|resource_name|resource_type排序。
  --start_time
    optional    integer    query    查询收藏信息的起始时间，UNIX时间戳，单位毫秒，不填时默认为当前时间。
  --type_list
    optional    array<string>    query    收藏类型列表，支持MICROMOLECULE|PROTEIN。
  --user_name_list
    optional    array<string>    query    收藏人名称列表。
```

## 请求示例

1. 执行 `hcloud eiHealth ListFavorite/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListFavorite/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_type_list": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": 1,
    "type_list": [
      "value1"
    ],
    "user_name_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListFavorite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  favorites.[N].id
    string    收藏ID。
  favorites.[N].type
    string    收藏类型。
  favorites.[N].user_id
    string    收藏者的用户ID。
  favorites.[N].user_name
    string    收藏者的用户名称。
  favorites.[N].create_time
    string    收藏时间。
  favorites.[N].resource_id
    string    资源ID。
  favorites.[N].resource_name
    string    资源名称。
  favorites.[N].resource_type
    string    资源类型。
  favorites.[N].display_info
    string    展示信息。
  favorites.[N].location_info
    string    定位信息。
  count
    integer    收藏总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 12,
  "favorites": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "display_info": "{\"smiles\":\"c1ccccc1\",\"molecule_name\":\"AA-173/40757587\"}",
      "id": "7ee3a638-aaba-469c-b3b6-a0680536517a",
      "location_info": "{\"receptor_idx\":\"1\",\"result_idx\":\"1\"}",
      "resource_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "resource_name": "demo-resource",
      "resource_type": "OPTIMIZATION",
      "type": "MOLECULE",
      "user_id": "c41e4714-1ca3-4613-90ae-f7d0cc7186dd",
      "user_name": "gwj-test-01"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
