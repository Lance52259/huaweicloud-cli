# ListCubeAndCatalogList

查询数据集列表

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datasets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --limit
    optional    integer    query    返回条目数。不传该参数时，默认查询前10条信息。 取值范围：[0,1000] 默认值：10
  --name
    optional    string    query    数据集名称
  --offset
    optional    integer    query    返回条目的起始offset。 取值范围：[0,1000] 默认值：0
  --sort_dir
    optional    string    query    是否降序
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ListCubeAndCatalogList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListCubeAndCatalogList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DataArtsInsight ListCubeAndCatalogList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据数量
  page_data.[N].create_date
    integer    创建时间
  page_data.[N].create_user
    string    创建人id
  page_data.[N].create_user_name
    string    创建人姓名
  page_data.[N].description
    string    描述
  page_data.[N].directory
    boolean    是否是文件夹
  page_data.[N].favorite
    integer    收藏夹
  page_data.[N].id
    string    id
  page_data.[N].name
    string    名称
  page_data.[N].permission_list.[N]
    array<string>    当前用户拥有的协同授权权限点。 edit，export，use，read
  page_data.[N].pid
    string    父级文件夹id
  page_data.[N].project_id
    string    项目id
  page_data.[N].status
    integer    状态
  page_data.[N].type
    string    类型。 datasource，dataset，dashboard，screen
  page_data.[N].update_date
    integer    修改时间
  page_data.[N].update_user
    string    修改人id
  page_data.[N].update_user_name
    string    修改人姓名
  page_data.[N].workspace_id
    string    工作空间 id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 24,
  "limit": null,
  "offset": null,
  "page_data": [
    {
      "create_date": 1694423238752,
      "create_user": "558def45cea249a2aa648a20e463e017",
      "create_user_name": "ei_modernbi_30034960_01",
      "description": null,
      "directory": false,
      "ds_id": "8a808046896e806801896e81bd0d0001",
      "ds_name": "dws",
      "ds_type": "DWS",
      "id": "049de25c-c2e8-4c8a-8102-a795b7518c85",
      "name": "info_zss_import_4",
      "permission_list": [
        "edit",
        "use"
      ],
      "pid": "-1",
      "project_id": "34ba64e53a0247b68cd75669a8cc17bd",
      "routing_strategy": "Direct",
      "status": 0,
      "table_alias": null,
      "table_name": null,
      "type": "table",
      "update_date": 1694429955263,
      "update_user": "558def45cea249a2aa648a20e463e017",
      "update_user_name": "ei_modernbi_30034960_01",
      "workspace_id": "f4678d13c5564e9894c0f853a835abdd"
    },
    {
      "create_date": 1688995997793,
      "create_user": "558def45cea249a2aa648a20e463e017",
      "create_user_name": "ei_modernbi_30034960_01",
      "description": null,
      "directory": false,
      "ds_id": "ff80808187c1c5000187c5b3a54d0004",
      "ds_name": "dwstest",
      "ds_type": "DWS",
      "id": "09094092-5efa-44ed-b537-3e76ac2a7e59",
      "name": "aaa",
      "permission_list": [
        "edit",
        "use"
      ],
      "pid": "-1",
      "project_id": "34ba64e53a0247b68cd75669a8cc17bd",
      "routing_strategy": null,
      "status": 0,
      "table_alias": null,
      "table_name": null,
      "type": "table",
      "update_date": 1688995997793,
      "update_user": "558def45cea249a2aa648a20e463e017",
      "update_user_name": "ei_modernbi_30034960_01",
      "workspace_id": "f4678d13c5564e9894c0f853a835abdd"
    }
  ],
  "sort_dir": null,
  "sort_key": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
