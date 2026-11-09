# UpdateWorkSpaceUserOrGroup

编辑工作空间用户或用户组

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/{{workspace_id}}/users/{{user_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户id
  --workspace_id
    required    string    path    工作空间id
  --type
    required    integer    body    用户类型，0:添加用户;1:添加用户组
  --groups.[N].id
    optional    string    body    用户组id
  --groups.[N].name
    optional    string    body    用户组名
  --roles_ids.[N].role_id
    optional    string    body    角色id，r00001：管理员；r00002：开发者；r00003：运维者；r00004：访客
  --user_ids.[N].domain_id
    optional    string    body    租户id
  --user_ids.[N].domain_name
    optional    string    body    租户名
  --user_ids.[N].is_domain_owner
    optional    boolean    body    是否是空间拥有者
  --user_ids.[N].user_id
    optional    string    body    用户id
  --user_ids.[N].user_name
    optional    string    body    用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "groups": [
      {
        "id": "string",
        "name": "string"
      }
    ],
    "roles_ids": [
      {
        "role_id": "string"
      }
    ],
    "type": 0,
    "user_ids": [
      {
        "domain_id": "string",
        "domain_name": "string",
        "is_domain_owner": true,
        "user_id": "string",
        "user_name": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "user_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
