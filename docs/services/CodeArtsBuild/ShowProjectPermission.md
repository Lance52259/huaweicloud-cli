# ShowProjectPermission

获取用户权限

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/domain/user-permission`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    CodeArts项目ID，32位数字、小写字母组合。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowProjectPermission --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.project_id
    string    工程编号
  result.create_permission
    boolean    用户是否有创建权限
  result.modify_permission
    boolean    用户是否有修改权限
  result.group_permission
    boolean    用户是否有分类权限
  result.delete_permission
    boolean    用户是否有删除权限。
  result.view_permission
    boolean    用户是否有查看权限。
  result.execute_permission
    boolean    用户是否有执行权限。
  result.copy_permission
    boolean    用户是否有克隆权限。
  result.forbidden_permission
    boolean    用户是否有禁用权限。
  result.manager_permission
    boolean    用户是否有管理权限。
  result.role_id
    string    角色ID
  result.role_name
    string    角色名
  result.role_ids.[N]
    array<string>    角色编码集合。
  result.role_names.[N]
    array<string>    角色名称集合。
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "copy_permission": true,
    "create_permission": true,
    "delete_permission": true,
    "execute_permission": true,
    "forbidden_permission": true,
    "group_permission": true,
    "manager_permission": true,
    "modify_permission": true,
    "project_id": "6ecbc5bac7c8442fb3d2563d53c13582",
    "role_id": 4,
    "role_ids": [
      4
    ],
    "role_name": "te_admin",
    "role_names": [
      "te_admin"
    ],
    "view_permission": true
  },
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
