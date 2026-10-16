# ListCgws

查询对端网关列表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/customer-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cgw_id
    optional    string    query    CustomerGateway ID
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
```

## 请求示例

```bash
hcloud VPN ListCgws --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  customer_gateways
    array    对端网关信息
  customer_gateways.bgp_asn
    integer    网关的bgp asn号
  customer_gateways.ca_certificate
    string    -
  customer_gateways.ca_certificate.expire_time
    string    证书过期时间
  customer_gateways.ca_certificate.id
    string    证书ID
  customer_gateways.ca_certificate.is_updatable
    boolean    是否能更新内容
  customer_gateways.ca_certificate.issuer
    string    证书颁发者
  customer_gateways.ca_certificate.serial_number
    string    证书序列号
  customer_gateways.ca_certificate.signature_algorithm
    string    签名算法
  customer_gateways.ca_certificate.subject
    string    证书主题
  customer_gateways.created_at
    string    创建时间
  customer_gateways.id
    string    网关的ID
  customer_gateways.id_type
    string    对端网关标识类型
  customer_gateways.id_value
    string    对端网关标识值
  customer_gateways.name
    string    网关名称
  customer_gateways.tags
    array    标签
  customer_gateways.tags.key
    string    标签的key
  customer_gateways.tags.value
    string    标签的value
  customer_gateways.updated_at
    string    更新时间
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  request_id
    string    请求id
  total_count
    integer    租户下对端网关总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "customer_gateways": [
    {
      "bgp_asn": 0,
      "ca_certificate": {
        "expire_time": "string",
        "id": "string",
        "is_updatable": true,
        "issuer": "string",
        "serial_number": "string",
        "signature_algorithm": "string",
        "subject": "string"
      },
      "created_at": "string",
      "id": "string",
      "id_type": "string",
      "id_value": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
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
