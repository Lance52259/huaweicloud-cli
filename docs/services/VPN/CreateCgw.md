# CreateCgw

创建租户用于与VPN网关相连的对端网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/customer-gateways`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --customer_gateway
    required    string    body    对端网关对象
  --customer_gateway.id_value
    required    string    body    对端网关标识值
  --customer_gateway.bgp_asn
    optional    integer    body    网关的bgp asn号
  --customer_gateway.ca_certificate
    optional    string    body    CA证书
  --customer_gateway.ca_certificate.content
    optional    string    body    对端网关CA证书内容
  --customer_gateway.ca_certificate.id
    optional    string    body    使用已有证书ID
  --customer_gateway.id_type
    optional    string    body    对端网关标识类型
  --customer_gateway.name
    optional    string    body    网关名称
  --customer_gateway.tags.[N].key
    optional    string    body    标签的key
  --customer_gateway.tags.[N].value
    optional    string    body    标签的value
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPN CreateCgw --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateCgw --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "customer_gateway": {
      "bgp_asn": 0,
      "ca_certificate": {
        "content": "string",
        "id": "string"
      },
      "id_type": "ip",
      "id_value": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPN CreateCgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  customer_gateway
    string    对端网关对象
  customer_gateway.id
    string    网关的ID
  customer_gateway.name
    string    网关名称
  customer_gateway.bgp_asn
    integer    网关的bgp asn号
  customer_gateway.id_type
    string    对端网关标识类型
  customer_gateway.id_value
    string    对端网关标识值
  customer_gateway.ca_certificate.id
    string    证书ID
  customer_gateway.ca_certificate.serial_number
    string    证书序列号
  customer_gateway.ca_certificate.signature_algorithm
    string    签名算法
  customer_gateway.ca_certificate.issuer
    string    证书颁发者
  customer_gateway.ca_certificate.subject
    string    证书主题
  customer_gateway.ca_certificate.expire_time
    string    证书过期时间
  customer_gateway.ca_certificate.is_updatable
    boolean    是否能更新内容
  customer_gateway.created_at
    string    创建时间
  customer_gateway.updated_at
    string    更新时间
  customer_gateway.tags.[N].key
    string    标签的key
  customer_gateway.tags.[N].value
    string    标签的value
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "customer_gateway": {
    "bgp_asn": 64512,
    "created_at": "2021-12-21T16:49:28.108+08:00",
    "id": "03c0aa3d-ebb0-4d5f-9be4-9d82473765d4",
    "id_type": "ip",
    "id_value": "10.12.13.21",
    "name": "stub-customer-gateway-id-1",
    "project_id": "065803628080d5e72fcac018766843e4",
    "updated_at": "2021-12-21T16:49:28.108+08:00"
  },
  "request_id": "285e43cb-0a96-4fe3-8b58-37f9b37fe59c"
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
