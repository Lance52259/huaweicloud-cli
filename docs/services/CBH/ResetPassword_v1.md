# ResetPassword

修改云堡垒机实例web登录admin用户密码。

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cbs/instance/password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --new_password
    required    string    body    admin用户修改后的新密码，8-32位，大写字母、小写字母、数字和特殊字符。
  --server_id
    required    string    body    云堡垒机实例ID，使用UUID格式。
```

## 请求示例

```bash
hcloud CBH ResetPassword/v1 --cli-profile=profileName --project_id=value --new_password=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_info
    string    请求得到的信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request info": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
