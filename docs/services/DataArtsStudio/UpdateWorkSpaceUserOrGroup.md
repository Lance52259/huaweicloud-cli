# UpdateWorkSpaceUserOrGroup

编辑工作空间用户或用户组

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/{{workspace_id}}/users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "groups": [
      {
        "id": "value",
        "name": "value"
      }
    ],
    "roles_ids": [
      {
        "role_id": "value"
      }
    ],
    "type": 1,
    "user_ids": [
      {
        "domain_id": "value",
        "domain_name": "value",
        "is_domain_owner": true,
        "user_id": "value",
        "user_name": "value"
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

```bash
hcloud DataArtsStudio UpdateWorkSpaceUserOrGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
