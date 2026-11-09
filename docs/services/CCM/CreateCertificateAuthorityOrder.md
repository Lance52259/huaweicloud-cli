# CreateCertificateAuthorityOrder

购买CA。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities/order`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --charging_mode
    required    integer    body    计费模式 0包周期
  --cloud_service_type
    required    string    body    云服务类型，固定为'hws.service.type.ccm'
  --is_auto_renew
    required    integer    body    是否自动续费 1是 0否
  --period_num
    required    integer    body    订购周期数
  --period_type
    required    integer    body    订购周期 2月 3年
  --product_infos.[N].cloud_service_type
    required    string    body    云服务类型，固定为'hws.service.type.ccm'
  --product_infos.[N].resource_spec_code
    required    string    body    资源规格编码，CA为"ca.duration"
  --product_infos.[N].resource_type
    required    string    body    资源类型，CA为"hws.resource.type.pca.duration"
  --subscription_num
    required    integer    body    订购数量
  --enterprise_project_id
    optional    string    body    企业项目ID
  --is_auto_pay
    optional    integer    body    是否自动支付 1是 0否 不填默认为0
  --promotion_info
    optional    string    body    折扣信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCM CreateCertificateAuthorityOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM CreateCertificateAuthorityOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "enterprise_project_id": "string",
    "is_auto_pay": 0,
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "cloud_service_type": "string",
        "resource_spec_code": "string",
        "resource_type": "string"
      }
    ],
    "promotion_info": "string",
    "subscription_num": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCM CreateCertificateAuthorityOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号。
  ca_ids.[N]
    array<string>    当前购买的CA证书ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ca_ids": [
    "4284547e-68ef-4a94-adea-9df1e5d8ad65",
    "211c079c-bab8-41af-8948-c5e2531232c6"
  ],
  "order_id": "CS1803192259ROA8U"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
