# UpdateWorkspace

更新工作空间名称、描述等信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --name
    required    string    body    工作空间名称
  --description
    optional    string    body    工作空间描述
  --view_bind_id
    optional    string    body    视图绑定的空间id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateWorkspace/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateWorkspace/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description of new workspace",
    "name": "newWorkspaceName",
    "view_bind_id": "362*******************cv651"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateWorkspace/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    工作空间id
  create_time
    string    创建时间
  update_time
    string    更新时间
  name
    string    工作空间名称
  description
    string    工作空间描述
  creator_id
    string    创建人id
  creator_name
    string    创建人名称
  modifier_id
    string    修改人id
  modifier_name
    string    修改人名称
  project_id
    string    所属项目id
  project_name
    string    所属项目名称
  domain_id
    string    所属租户id
  domain_name
    string    所属租户名称
  enterprise_project_id
    string    企业项目id
  enterprise_project_name
    string    企业项目名称
  is_view
    boolean    是否是视图
  region_id
    string    区域id
  view_bind_id
    string    视图绑定的空间id
  view_bind_name
    string    视图绑定的空间名称
  workspace_agency_list.[N].project_id
    string    委托空间所属项目id
  workspace_agency_list.[N].id
    string    空间委托id
  workspace_agency_list.[N].name
    string    空间委托名称
  workspace_agency_list.[N].region_id
    string    委托空间所属region id
  workspace_agency_list.[N].workspace_attribution
    string    THIS_ACCOUNT:本账号空间,CROSS_ACCOUNT:跨账号空间
  workspace_agency_list.[N].agency_version
    string    委托版本
  workspace_agency_list.[N].domain_id
    string    委托租户id
  workspace_agency_list.[N].domain_name
    string    委托租户名称
  workspace_agency_list.[N].iam_agency_id
    string    iam委托id
  workspace_agency_list.[N].iam_agency_name
    string    iam委托名称
  workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    资源规格编码
  workspace_agency_list.[N].selected
    boolean    是否被视图选中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2024-07-02T09:25:17Z+0800",
  "creator_id": "b4*****************************46a",
  "creator_name": "l0******",
  "description": "description of new workspace",
  "domain_id": "ac*****************************bf4",
  "domain_name": "scc****09",
  "enterprise_project_id": "",
  "enterprise_project_name": "",
  "id": "39*************bf",
  "is_view": false,
  "modifier_id": "b4*****************************46a",
  "modifier_name": "l0******",
  "name": "newWorkspaceName",
  "project_id": "15**************************da6",
  "project_name": "project_name",
  "region_id": "region_id",
  "update_time": "2024-07-02T09:25:17Z+0800",
  "view_bind_id": "362*******************cv651",
  "view_bind_name": "",
  "workspace_agency_list": []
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
