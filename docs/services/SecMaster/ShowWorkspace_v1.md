# ShowWorkspace

查询工作空间名称、描述等详情信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowWorkspace/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace.id
    string    工作空间id
  workspace.create_time
    string    创建时间
  workspace.update_time
    string    更新时间
  workspace.name
    string    工作空间名称
  workspace.description
    string    工作空间描述
  workspace.creator_id
    string    创建人id
  workspace.creator_name
    string    创建人名称
  workspace.modifier_id
    string    修改人id
  workspace.modifier_name
    string    修改人名称
  workspace.project_id
    string    所属项目id
  workspace.project_name
    string    所属项目名称
  workspace.domain_id
    string    所属租户id
  workspace.domain_name
    string    所属租户名称
  workspace.enterprise_project_id
    string    企业项目id
  workspace.enterprise_project_name
    string    企业项目名称
  workspace.is_view
    boolean    是否是视图
  workspace.region_id
    string    区域id
  workspace.view_bind_id
    string    视图绑定的空间id
  workspace.view_bind_name
    string    视图绑定的空间名称
  workspace.workspace_agency_list.[N].project_id
    string    委托空间所属项目id
  workspace.workspace_agency_list.[N].id
    string    空间委托id
  workspace.workspace_agency_list.[N].name
    string    空间委托名称
  workspace.workspace_agency_list.[N].region_id
    string    委托空间所属region id
  workspace.workspace_agency_list.[N].workspace_attribution
    string    THIS_ACCOUNT:本账号空间,CROSS_ACCOUNT:跨账号空间
  workspace.workspace_agency_list.[N].agency_version
    string    委托版本
  workspace.workspace_agency_list.[N].domain_id
    string    委托租户id
  workspace.workspace_agency_list.[N].domain_name
    string    委托租户名称
  workspace.workspace_agency_list.[N].iam_agency_id
    string    iam委托id
  workspace.workspace_agency_list.[N].iam_agency_name
    string    iam委托名称
  workspace.workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    资源规格编码
  workspace.workspace_agency_list.[N].selected
    boolean    是否被视图选中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workspace": {
    "create_time": "2024-07-02T09:25:17Z+0800",
    "creator_id": "b4*****************************46a",
    "creator_name": "l0******",
    "description": "my workspace",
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
