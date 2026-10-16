# ListWorkspace

查询工作空间列表，响应消息体中包含详细信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目id，指定此参数会只返回该企业项目id下的工作空间。默认显示所有工作空间。
  --filter_accessible
    optional    boolean    query    该参数用于筛选可访问的工作空间。指定该参数为true，则会筛选掉当前用户无权限访问的工作空间。该参数默认为false，即为显示所有工作空间。
  --limit
    optional    integer    query    指定每一页返回的最大条目数，默认为'1000'。
  --name
    optional    string    query    工作空间名称查询参数，指定此参数会模糊查询该名称的工作空间。默认显示所有工作空间。
  --offset
    optional    integer    query    分页列表的起始页，默认为'0'。
  --order
    optional    string    query    可选值。'asc'为递增排序。'desc'为递减排序，默认为'desc'。
  --sort_by
    optional    string    query    指定排序字段，可选'name'、'update_time'、'status'，默认是'name'。
```

## 请求示例

1. 执行 `hcloud ModelArts ListWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "filter_accessible": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "sort_by": "value"
  }
}
```

```bash
hcloud ModelArts ListWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    工作空间的总数。
  count
    integer    此次请求返回的工作空间个数。
  workspaces.[N].owner
    string    创建者名称。
  workspaces.[N].auth_type
    string    授权类型。默认值为PUBLIC。
    - PUBLIC：租户内部公开访问。
    - PRIVATE：仅创建者和主账号可访问。
    - INTERNAL：创建者、主账号、指定IAM子账号可访问，需要与grants参数配合使用。
  workspaces.[N].enterprise_project_id
    string    企业项目ID。
  workspaces.[N].update_time
    integer    最后修改时间，UTC。
  workspaces.[N].create_time
    integer    创建时间，UTC。
  workspaces.[N].enterprise_project_name
    string    企业项目名称。
  workspaces.[N].name
    string    工作空间名称。
  workspaces.[N].description
    string    工作空间描述。
  workspaces.[N].id
    string    工作空间ID，系统生成的32位UUID，不带橫线。默认的工作空间id为'0'。
  workspaces.[N].status
    string    工作空间状态。
    - CREATE_FAILED：创建失败。
    - NORMAL：状态正常。
    - DELETING：正在删除。
    - DELETE_FAILED：删除失败。
  workspaces.[N].status_info
    string    状态描述，默认为空。该字段会补充显示状态的详细信息。如删除失败时，可通过该字段查看删除失败的原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "total_count": 10,
  "workspaces": [
    {
      "auth_type": "public",
      "create_time": 1460000010000,
      "description": "",
      "enterprise_project_id": "***b0091-887f-4839-9929-cbc884f1e***",
      "enterprise_project_name": "default",
      "id": 0,
      "name": "default",
      "owner": "testUser",
      "status": "NORMAL",
      "status_info": "",
      "update_time": 1460000010000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
