# UpdatePlaybook

修改剧本

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    剧本ID
  --workspace_id
    required    string    path    工作空间ID
  --active_version_id
    optional    string    body    启用的剧本版本ID
  --description
    optional    string    body    描述
  --enabled
    optional    boolean    body    是否启用
  --name
    optional    string    body    剧本名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdatePlaybook/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePlaybook/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "active_version_id": "active_version_id",
    "description": "This is a description.",
    "enabled": true,
    "name": "名称"
  },
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdatePlaybook/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.id
    string    剧本ID
  data.name
    string    剧本名称
  data.description
    string    描述信息
  data.create_time
    string    剧本创建时间
  data.update_time
    string    剧本更新时间
  data.project_id
    string    项目ID
  data.version_id
    string    剧本版本ID
  data.enabled
    boolean    是否启用
  data.workspace_id
    string    工作空间ID
  data.approve_role
    string    审核用户角色
  data.user_role
    string    用户角色
  data.edit_role
    string    编辑用户角色
  data.owner_id
    string    所有者ID
  data.version
    string    版本号
  data.dataclass_name
    string    数据类名称
  data.dataclass_id
    string    数据类ID
  data.unaudited_version_id
    string    待审核剧本版本ID
  data.reject_version_id
    string    已驳回剧本版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "approve_role": "approve",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "dataclass_id": "string",
    "dataclass_name": "string",
    "description": "This is a description.",
    "edit_role": "editor",
    "enabled": true,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "name",
    "owner_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "reject_version_id": "string",
    "unaudited_version_id": "string",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "user_role": "string",
    "version": "v1.1.1",
    "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "workspace_id": "string"
  },
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
