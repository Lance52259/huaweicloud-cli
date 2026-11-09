# BatchUpdateApplicationPermissions

批量修改应用权限。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v3/applications/permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_ids.[N]
    required    array<string>    body    应用列表
  --project_id
    required    string    body    项目id
  --roles.[N].can_copy
    required    boolean    body    是否具有复制权限
  --roles.[N].can_create_env
    required    boolean    body    是否具有创建环境权限
  --roles.[N].can_delete
    required    boolean    body    是否具有删除权限
  --roles.[N].can_disable
    required    boolean    body    是否具有禁用权限
  --roles.[N].can_execute
    required    boolean    body    是否具有执行权限
  --roles.[N].can_manage
    required    boolean    body    是否具有权限管理权限
  --roles.[N].can_modify
    required    boolean    body    是否具有编辑权限
  --roles.[N].can_view
    required    boolean    body    是否具有查看权限
  --roles.[N].dev_role_id
    required    string    body    角色id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "23201f4b63a840dfb467f3f229e27dd8",
    "roles": [
      {
        "can_copy": true,
        "can_create_env": true,
        "can_delete": true,
        "can_disable": true,
        "can_execute": true,
        "can_manage": true,
        "can_modify": true,
        "can_view": true,
        "dev_role_id": "b28dcb1b62aa41fea900ad17f918b82b"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
