# ShowProjectJobPermission

获取任务权限矩阵

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/permission`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --project_id
    required    string    query    CodeArts项目ID，32位数字、小写字母组合。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowProjectJobPermission --cli-profile=profileName --job_id=value --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.role_id
    integer    角色ID
  result.job_id
    string    任务ID
  result.is_modify
    boolean    是否有修改任务权限
  result.is_delete
    boolean    是否有删除任务权限
  result.is_view
    boolean    是否有查看任务权限
  result.is_execute
    boolean    是否有执行任务权限
  result.is_copy
    boolean    是否有复制任务权限
  result.is_forbidden
    boolean    是否有禁用任务权限
  result.is_manager
    boolean    是否有管理任务权限
  result.create_time
    string    任务创建时间
  result.last_update_time
    string    任务最后修改时间
  result.count
    integer    次数
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "count": 0,
    "create_time": "2024-09-20T06:38:49.000+00:00",
    "is_copy": true,
    "is_delete": true,
    "is_execute": true,
    "is_forbidden": true,
    "is_manager": true,
    "is_modify": true,
    "is_view": true,
    "job_id": "c798139500d2456d82d95d108f182b5a",
    "last_update_time": "2024-09-20T06:38:49.000+00:00",
    "role_id": -1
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
