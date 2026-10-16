# BatchUpdateJobRolePermission

批量修改任务权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/job/permissions/batch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "permissions": [
      {
        "count": 1,
        "devuc_role_id": "value",
        "id": 1,
        "is_copy": true,
        "is_delete": true,
        "is_execute": true,
        "is_forbidden": true,
        "is_manager": true,
        "is_modify": true,
        "is_view": true,
        "role_id": 1,
        "role_name": "value"
      }
    ],
    "project_id": "value",
    "project_switch": true
  }
}
```

```bash
hcloud CodeArtsBuild BatchUpdateJobRolePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
