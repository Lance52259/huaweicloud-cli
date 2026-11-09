# UpdateEnvironmentPermission

编辑环境权限。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/applications/{{application_id}}/environments/{{environment_id}}/permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
  --permission_name
    optional    string    body    权限名称，can_view：查看权限；can_edit：编辑权限；can_delete：删除权限；can_deploy：部署权限；can_manage：权限管理权限
  --permission_value
    optional    boolean    body    true 有权限，false 无权限
  --role_id
    optional    string    body    角色id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateEnvironmentPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateEnvironmentPermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "permission_name": "can_edit",
    "permission_value": true,
    "role_id": "fb3ecb58-9e5e-4181-a77e-4278a86c4db8"
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateEnvironmentPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.id
    integer    权限id
  result.role_id
    string    角色id
  result.devuc_role_id_list.[N]
    array<string>    角色id列表
  result.role_type
    string    角色类型， environment-creator： 环境创建者； project： 项目管理员；template-customized-inst：系统角色； template-project-customized、project-customized：自定义角色
  result.name
    string    角色名称
  result.region
    string    局点信息
  result.environment_id
    string    环境id
  result.can_view
    boolean    是否有查看权限
  result.can_edit
    boolean    是否有编辑权限
  result.can_delete
    boolean    是否有删除权限
  result.can_deploy
    boolean    是否有部署权限
  result.can_manage
    boolean    是否有权限管理权限
  result.create_time
    string    创建时间
  result.update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": null,
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": null,
    "name": null,
    "region": "region",
    "role_id": "0",
    "role_type": "environment-creator",
    "update_time": null
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
