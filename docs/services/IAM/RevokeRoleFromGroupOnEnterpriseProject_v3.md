# RevokeRoleFromGroupOnEnterpriseProject

该接口用于删除企业项目关联用户组的权限。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`DELETE /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/groups/{{group_id}}/roles/{{role_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目ID。
  --group_id
    required    string    path    用户组ID。
  --role_id
    required    string    path    权限ID。
```

## 请求示例

```bash
hcloud IAM RevokeRoleFromGroupOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --group_id=value --role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "Illegal request",
    "title": "Bad Request"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "Authentication failed",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "Forbidden operation",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": {
    "code": 404,
    "message": "Resource not found",
    "title": "Not Found"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
