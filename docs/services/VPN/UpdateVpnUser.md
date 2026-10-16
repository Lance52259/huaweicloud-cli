# UpdateVpnUser

修改VPN用户

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户ID
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --user.description
    optional    string    body    用户描述
  --user.static_ip
    optional    string    body    静态客户端IP地址，disable表示随机分配客户端IP
  --user.user_group_id
    optional    string    body    所属用户组ID
```

## 请求示例

1. 执行 `hcloud VPN UpdateVpnUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN UpdateVpnUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user": {
      "description": "value",
      "static_ip": "value",
      "user_group_id": "value"
    }
  },
  "path": {
    "project_id": "value",
    "user_id": "value",
    "vpn_server_id": "value"
  }
}
```

```bash
hcloud VPN UpdateVpnUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  user
    string    VPN用户
  user.created_at
    string    创建时间
  user.description
    string    用户描述
  user.id
    string    用户ID
  user.name
    string    用户名称
  user.static_ip
    string    静态客户端IP地址，disable表示随机分配客户端IP
  user.updated_at
    string    更新时间
  user.user_group_id
    string    所属用户组ID
  user.user_group_name
    string    所属用户组名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "user": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "description": "string",
    "id": "string",
    "name": "string",
    "static_ip": "string",
    "updated_at": "2023-02-08T02:39:50.032Z",
    "user_group_id": "string",
    "user_group_name": "string"
  }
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
