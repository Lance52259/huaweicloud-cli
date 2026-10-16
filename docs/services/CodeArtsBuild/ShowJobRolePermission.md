# ShowJobRolePermission

获取构建任务的角色权限矩阵信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/permission/role`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobRolePermission --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].id
    integer    数据库中ID
  result.[N].role_id
    integer    角色ID
  result.[N].role_name
    string    角色名
  result.[N].job_id
    string    任务ID
  result.[N].is_modify
    boolean    是否有修改任务权限
  result.[N].is_delete
    boolean    是否有删除任务权限
  result.[N].is_view
    boolean    是否有查看任务权限
  result.[N].is_execute
    boolean    是否有执行任务权限
  result.[N].is_copy
    boolean    是否有复制任务权限
  result.[N].is_forbidden
    boolean    是否有禁用任务权限
  result.[N].is_manager
    boolean    是否有管理任务权限
  result.[N].create_time
    string    任务创建时间
  result.[N].last_update_time
    string    任务最后修改时间
  result.[N].count
    integer    次数
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "count": 0,
      "create_time": "Jun 5, 2024 4:00:58 PM",
      "id": 542477536,
      "is_copy": true,
      "is_delete": true,
      "is_execute": true,
      "is_forbidden": true,
      "is_manager": true,
      "is_modify": true,
      "is_view": true,
      "job_id": "4bfc5e0fb6ac4bd5b603686c38c4e482",
      "last_update_time": "Jun 5, 2024 4:00:58 PM",
      "role_id": -1,
      "role_name": "project_admin"
    }
  ],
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
