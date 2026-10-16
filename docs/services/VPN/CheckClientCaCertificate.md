# CheckClientCaCertificate

创建服务端时，可以先调用客户端CA的预校验API，检查CA的合法性

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/client-ca-certificates/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --client_ca_certificate.content
    required    string    body    内容
  --client_ca_certificate.name
    optional    string    body    证书名
```

## 请求示例

```bash
hcloud VPN CheckClientCaCertificate --cli-profile=profileName --project_id=value --client_ca_certificate.content=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  expiration_time
    string    过期时间
  issuer
    string    颁发者
  name
    string    证书名
  serial_number
    string    序列号
  signature_algorithm
    string    客户端 CA 证书签名算法
  subject
    string    主体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expiration_time": "2023-02-08T02:39:50.032Z",
  "issuer": "xxxxx",
  "name": "client_ca_8sux3d",
  "serial_number": "5316xxxxxxxxxxxxx6819",
  "signature_algorithm": "SHA256",
  "subject": "C = CN, O = Huawei, CN = XXX"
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
