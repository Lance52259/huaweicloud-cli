# ModifySecurityAdmin

创建或更新安全管理员。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/admin`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --manager_id
    optional    string    body    管理员id, 管理员类型为用户时, 请传入iam用户id; 管理员类型为用户组时, 请传入iam用户组id
  --manager_name
    optional    string    body    管理员名称, 管理员类型为用户时, 请传入iam用户名称; 管理员类型为用户组时, 请传入iam用户组名称
  --manager_type
    optional    string    body    管理员类型, USER:用户, USER_GROUP:用户组
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ModifySecurityAdmin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ModifySecurityAdmin --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "manager_id": "value",
    "manager_name": "value",
    "manager_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ModifySecurityAdmin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  manager_type
    string    管理员类型, USER:用户, USER_GROUP:用户组
  manager_id
    string    管理员id, 管理员类型为用户时, 请传入iam用户id; 管理员类型为用户组时, 请传入iam用户组id
  manager_name
    string    管理员名称, 管理员类型为用户时, 请传入iam用户名称; 管理员类型为用户组时, 请传入iam用户组名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "manager_id": "0833a5737480d53b2f25c010dc1a7b88",
  "manager_name": "test_user",
  "manager_type": "USER"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
