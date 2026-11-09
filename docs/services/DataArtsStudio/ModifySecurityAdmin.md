# ModifySecurityAdmin

创建或更新安全管理员。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/admin`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ModifySecurityAdmin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ModifySecurityAdmin --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "manager_id": "string",
    "manager_name": "string",
    "manager_type": "USER"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ModifySecurityAdmin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
