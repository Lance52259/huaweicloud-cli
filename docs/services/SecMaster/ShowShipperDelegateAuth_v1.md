# ShowShipperDelegateAuth

获取委托权限

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/delegate/auth/{{domain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    账号ID
  --workspace_id
    required    string    path    工作空间ID
  --agency_name
    required    string    query    委托的名称。委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务器的临时凭证。
```

## 请求示例

```bash
hcloud SecMaster ShowShipperDelegateAuth/v1 --cli-profile=profileName --project_id=value --domain_id=value --workspace_id=value --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  msg
    string    返回的状态信息，用于描述当前请求的结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "msg": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
