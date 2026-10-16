# ListEnterpriseProjectsForUser

该接口可用于查询用户所关联的企业项目。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/users/{{user_id}}/enterprise-projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    待查询用户ID。
```

## 请求示例

```bash
hcloud IAM ListEnterpriseProjectsForUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise-projects.[N].projectId
    string    项目Id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise-projects": [
    {
      "projectId": "dd87a1a8-8602-45a8-8145-393af4c950dd"
    },
    {
      "projectId": "dd87a1a8-8602-45a8-8145-393af4c950dd"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find user: 0227eaa080337c1f6ec014394a20a3."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
