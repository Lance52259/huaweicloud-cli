# ShowVpnAccessPolicy

查询VPN访问策略

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    VPN访问策略ID
  --vpn_server_id
    required    string    path    VPN服务端 ID
```

## 请求示例

```bash
hcloud VPN ShowVpnAccessPolicy --cli-profile=profileName --project_id=value --policy_id=value --vpn_server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_policy
    string    VPN访问策略请求体对象
  access_policy.created_at
    string    创建时间
  access_policy.description
    string    访问策略描述
  access_policy.dest_ip_cidrs
    array    目的IP网段列表
  access_policy.id
    string    访问策略ID
  access_policy.name
    string    访问策略名称
  access_policy.type
    string    访问策略类型
  access_policy.updated_at
    string    更新时间
  access_policy.user_group_id
    string    关联用户组ID
  access_policy.user_group_name
    string    关联用户组名称
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_policy": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "description": "string",
    "dest_ip_cidrs": [
      "string"
    ],
    "id": "string",
    "name": "string",
    "type": "string",
    "updated_at": "2023-02-08T02:39:50.032Z",
    "user_group_id": "string",
    "user_group_name": "string"
  },
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
