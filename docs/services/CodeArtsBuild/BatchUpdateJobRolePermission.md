# BatchUpdateJobRolePermission

批量修改任务权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/job/permissions/batch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_ids.[N]
    optional    array<string>    body    任务id集合
  --permissions.[N].count
    optional    integer    body    数量
  --permissions.[N].devuc_role_id
    optional    string    body    devuc的角色ID
  --permissions.[N].id
    optional    integer    body    主键ID
  --permissions.[N].is_copy
    optional    boolean    body    复制权限
  --permissions.[N].is_delete
    optional    boolean    body    删除权限
  --permissions.[N].is_execute
    optional    boolean    body    执行权限
  --permissions.[N].is_forbidden
    optional    boolean    body    禁用权限
  --permissions.[N].is_manager
    optional    boolean    body    管理权限
  --permissions.[N].is_modify
    optional    boolean    body    修改权限
  --permissions.[N].is_view
    optional    boolean    body    查看权限
  --permissions.[N].role_id
    optional    integer    body    角色ID
  --permissions.[N].role_name
    optional    string    body    角色名称
  --project_id
    optional    string    body    CodeArts项目ID。获取方式请参考[获取CodeArts项目ID](https://support.huaweicloud.com/api-codeci/cloudbuild_03_0022.html)。
  --project_switch
    optional    boolean    body    是否同步最新项目权限
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "permissions": [
      {
        "count": 0,
        "devuc_role_id": "string",
        "id": 0,
        "is_copy": true,
        "is_delete": true,
        "is_execute": true,
        "is_forbidden": true,
        "is_manager": true,
        "is_modify": true,
        "is_view": true,
        "role_id": 0,
        "role_name": "string"
      }
    ],
    "project_id": "66936fb8ea74472dbe7b05a46a50e62c",
    "project_switch": false
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result
    string    结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
