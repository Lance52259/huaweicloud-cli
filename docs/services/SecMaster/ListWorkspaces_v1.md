# ListWorkspaces

可通过工作空间名称、工作空间描述、创建时间等条件对租户的工作空间进行筛选。

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数
  --offset
    required    integer    query    偏移量
    指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，
  --create_time_end
    optional    string    query    创建时间结束，例如2024-04-2T16:08:09Z+0800
  --create_time_start
    optional    string    query    创建时间开始，例如2024-04-26T16:08:09Z+0800
  --description
    optional    string    query    描述查询
  --enterprise_project_id
    optional    string    query    企业项目的项目id
  --ids
    optional    string    query    工作空间id数组，英文逗号分隔
  --is_view
    optional    boolean    query    是否查询视图 true or false
  --name
    optional    string    query    名称查询
  --normal_project_id
    optional    string    query    普通项目的项目id
  --region_id
    optional    string    query    区域id
  --view_bind_id
    optional    string    query    视图绑定的空间id
  --view_bind_name
    optional    string    query    视图绑定的空间名称
```

## 请求示例

1. 执行 `hcloud SecMaster ListWorkspaces/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListWorkspaces/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_time_end": "value",
    "create_time_start": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "ids": "value",
    "is_view": true,
    "limit": 1,
    "name": "value",
    "normal_project_id": "value",
    "offset": 1,
    "region_id": "value",
    "view_bind_id": "value",
    "view_bind_name": "value"
  }
}
```

```bash
hcloud SecMaster ListWorkspaces/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspaces.[N].id
    string    工作空间id
  workspaces.[N].create_time
    string    创建时间
  workspaces.[N].update_time
    string    更新时间
  workspaces.[N].name
    string    工作空间名称
  workspaces.[N].description
    string    工作空间描述
  workspaces.[N].creator_id
    string    创建人id
  workspaces.[N].creator_name
    string    创建人名称
  workspaces.[N].modifier_id
    string    修改人id
  workspaces.[N].modifier_name
    string    修改人名称
  workspaces.[N].project_id
    string    所属项目id
  workspaces.[N].project_name
    string    所属项目名称
  workspaces.[N].domain_id
    string    所属租户id
  workspaces.[N].domain_name
    string    所属租户名称
  workspaces.[N].enterprise_project_id
    string    企业项目id
  workspaces.[N].enterprise_project_name
    string    企业项目名称
  workspaces.[N].is_view
    boolean    是否是视图
  workspaces.[N].region_id
    string    区域id
  workspaces.[N].view_bind_id
    string    视图绑定的空间id
  workspaces.[N].view_bind_name
    string    视图绑定的空间名称
  workspaces.[N].workspace_agency_list.[N].project_id
    string    委托空间所属项目id
  workspaces.[N].workspace_agency_list.[N].id
    string    空间委托id
  workspaces.[N].workspace_agency_list.[N].name
    string    空间委托名称
  workspaces.[N].workspace_agency_list.[N].region_id
    string    委托空间所属region id
  workspaces.[N].workspace_agency_list.[N].workspace_attribution
    string    THIS_ACCOUNT:本账号空间,CROSS_ACCOUNT:跨账号空间
  workspaces.[N].workspace_agency_list.[N].agency_version
    string    委托版本
  workspaces.[N].workspace_agency_list.[N].domain_id
    string    委托租户id
  workspaces.[N].workspace_agency_list.[N].domain_name
    string    委托租户名称
  workspaces.[N].workspace_agency_list.[N].iam_agency_id
    string    iam委托id
  workspaces.[N].workspace_agency_list.[N].iam_agency_name
    string    iam委托名称
  workspaces.[N].workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    资源规格编码
  workspaces.[N].workspace_agency_list.[N].selected
    boolean    是否被视图选中
  count
    number    数据总量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "workspaces": [
    {
      "create_time": "2024-07-02T09:25:17Z+0800",
      "creator_id": "b4*****************************46a",
      "creator_name": "l0******",
      "description": "description of workspace",
      "domain_id": "ac*****************************bf4",
      "domain_name": "scc****09",
      "enterprise_project_id": "",
      "enterprise_project_name": "",
      "id": "39*************bf",
      "is_view": false,
      "modifier_id": "",
      "modifier_name": "",
      "name": "workspaceName",
      "project_id": "15**************************da6",
      "project_name": "project_name",
      "region_id": "region_id",
      "update_time": "2024-07-02T09:25:17Z+0800",
      "view_bind_id": "",
      "view_bind_name": "",
      "workspace_agency_list": []
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
