# ListUserApp

获取用户所属空间的应用列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_names
    optional    array<string>    query    空间名称列表，支持查询多个空间下的镜像。
  --end_create_time
    optional    integer    query    最大创建时间。
  --end_update_time
    optional    integer    query    最大更新时间。
  --id
    optional    string    query    应用ID，支持精确搜索。
  --is_creator
    optional    boolean    query    是否仅展示本人创建资源。
  --labels
    optional    array<string>    query    标签列表。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --name
    optional    string    query    应用名称，支持模糊搜索。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --sort_by
    optional    string    query    排序规则，目前默认时间降序，支持根据create_time|update_time排序。
  --sort_dir
    optional    string    query    排序规则，目前默认时间降序。
  --start_create_time
    optional    integer    query    最小创建时间。
  --start_update_time
    optional    integer    query    最小更新时间。
  --summary
    optional    string    query    短描述，支持模糊搜索。
```

## 请求示例

1. 执行 `hcloud eiHealth ListUserApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListUserApp/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "eihealth_project_names": [
      "value1"
    ],
    "end_create_time": 1,
    "end_update_time": 1,
    "id": "value",
    "is_creator": true,
    "labels": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_by": "value",
    "sort_dir": "value",
    "start_create_time": 1,
    "start_update_time": 1,
    "summary": "value"
  }
}
```

```bash
hcloud eiHealth ListUserApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apps.[N].id
    string    应用ID。
  apps.[N].name
    string    应用名称。
  apps.[N].eihealth_project_id
    string    应用所属空间ID。
  apps.[N].eihealth_project_name
    string    应用所属空间名称。
  apps.[N].version
    string    应用版本。
  apps.[N].summary
    string    应用简述。
  apps.[N].description
    string    应用描述。
  apps.[N].labels.[N]
    array<string>    应用标签。
  apps.[N].create_time
    string    创建应用时间。
  apps.[N].update_time
    string    更新应用时间。
  apps.[N].user_name
    string    创建应用的用户名。
  apps.[N].source_project_name
    string    源项目名称。
  apps.[N].source_resource_id
    string    源资源ID。
  apps.[N].icon
    string    图标base64编码。
  count
    integer    应用总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "description": "description",
      "eihealth_project_id": "project-id",
      "eihealth_project_name": "project-name",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "labels": [
        "labelA",
        "labelB"
      ],
      "name": "demo-app",
      "summary": "summary",
      "update_time": "2021-01-30T02:53:26Z",
      "user_name": "gwj-test-01",
      "version": "1.0.0"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
