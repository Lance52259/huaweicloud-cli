# CreateVpnAccessPolicy

创建VPN访问策略

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --access_policy
    required    string    body    创建VPN访问策略请求体对象
  --access_policy.dest_ip_cidrs.[N]
    required    array<string>    body    目的IP网段列表，至少有一个网段
  --access_policy.name
    required    string    body    访问策略名称
  --access_policy.user_group_id
    required    string    body    关联用户组ID
  --access_policy.description
    optional    string    body    访问策略描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN CreateVpnAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateVpnAccessPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_policy": {
      "description": "string",
      "dest_ip_cidrs": [
        {}
      ],
      "name": "string",
      "user_group_id": "string"
    }
  },
  "path": {
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN CreateVpnAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_policy.id
    string    访问策略ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_policy": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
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
