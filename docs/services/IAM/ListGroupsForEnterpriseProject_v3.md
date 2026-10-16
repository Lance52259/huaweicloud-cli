# ListGroupsForEnterpriseProject

该接口可用于查询企业项目关联的用户组。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    待查询的企业项目Id。
```

## 请求示例

```bash
hcloud IAM ListGroupsForEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].createTime
    integer    用户组创建时间。
  groups.[N].description
    string    用户组描述。
  groups.[N].domainId
    string    租户Id。
  groups.[N].id
    string    用户组Id。
  groups.[N].name
    string    用户组名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "createTime": 1552093271000,
      "description": null,
      "domainId": "dc7f62ae236c47b8836014c16d64db91",
      "id": "e6bde2403bda43e2813a1a684896342b",
      "name": "auth"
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
  "error_msg": "Could not find domain: dda1a8-8602-45a8-8145-393af4c950dd."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
