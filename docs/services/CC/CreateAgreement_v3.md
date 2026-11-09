# CreateAgreement

创建合约

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/agreement`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    domain_id
  --agreement.agreement_type
    optional    string    body    合约类型:
    - DC_OUT_TRAFFIC_FEE_CONFIRM: 出云流量费确认函
  --agreement.url
    optional    string    body    合约url
```

## 请求示例

```bash
hcloud CC CreateAgreement/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  agreement.domain_id
    string    domain id
  agreement.agreement_id
    string    合约id
  agreement.agreement_type
    string    合约类型:
    - DC_OUT_TRAFFIC_FEE_CONFIRM: 出云流量费确认函
  agreement.agreement_status
    string    合约状态:
    - SIGNED: 已签约
    - UNSIGNED: 未签约
    - NOT_READY: 未上线
  agreement.url
    string    合约url
  agreement.signed_time
    string    签约时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agreement": {
    "agreement_id": "string",
    "agreement_status": "SIGNED",
    "agreement_type": "DC_OUT_TRAFFIC_FEE_CONFIRM",
    "domain_id": "string",
    "signed_time": "string",
    "url": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
