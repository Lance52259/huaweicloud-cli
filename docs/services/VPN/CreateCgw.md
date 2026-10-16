# CreateCgw

创建租户用于与VPN网关相连的对端网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/customer-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --customer_gateway.id_value
    required    string    body    对端网关标识值
  --customer_gateway.bgp_asn
    optional    integer    body    网关的bgp asn号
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

1. 执行 `hcloud VPN CreateCgw --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateCgw --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "customer_gateway": {
      "bgp_asn": 1,
      "ca_certificate": {
        "content": "value",
        "id": "value"
      },
      "id_type": "value",
      "id_value": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPN CreateCgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
