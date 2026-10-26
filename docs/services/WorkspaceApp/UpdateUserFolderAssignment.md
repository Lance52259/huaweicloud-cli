# UpdateUserFolderAssignment

创建个人存储目录，已存在对应目录时，仅更新策略不会重复创建目录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/assign-folder`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --storage_id
    required    string    path    WKS存储ID。
  --items.[N].attach
    required    string    body    目标用户。
  --items.[N].policy_statement_id
    required    string    body    策略ID。
```

## 请求示例

```bash
hcloud WorkspaceApp UpdateUserFolderAssignment --cli-profile=profileName --project_id=value --storage_id=value --items.[N].attach=value --items.[N].policy_statement_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
