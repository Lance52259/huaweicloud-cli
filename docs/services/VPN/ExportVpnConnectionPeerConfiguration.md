# ExportVpnConnectionPeerConfiguration

根据连接ID、设备厂商、型号、版本，导出指定VPN连接对应的配置文件

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}/peer-configuration/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_connection_id
    required    string    path    vpn连接ID
  --model
    required    string    body    设备型号
  --type
    required    string    body    设备系列
  --vendor
    required    string    body    设备厂商
  --version
    required    string    body    设备版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN ExportVpnConnectionPeerConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN ExportVpnConnectionPeerConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "model": "value",
    "type": "value",
    "vendor": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value",
    "vpn_connection_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN ExportVpnConnectionPeerConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  peer_config
    string    对端配置
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "peer_config": "string",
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
