# UpdateSecurityMemberPermissionExpireTime

批量变更权限有效期

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/permission-governance/batch-update-expire-time`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --expire_time
    optional    integer    body    到期时间
  --ids.[N]
    optional    array<string>    body    id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateSecurityMemberPermissionExpireTime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateSecurityMemberPermissionExpireTime --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "expire_time": 1762185600000,
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateSecurityMemberPermissionExpireTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    权限id
  results.[N].message
    string    更新有效期结果信息
  results.[N].status
    integer    更新结果状态。1成功 0失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": "d8663da89c9a43efae8b6a8fa7a3892e",
      "message": null,
      "status": 1
    }
  ]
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
