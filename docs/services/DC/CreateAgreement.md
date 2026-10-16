# CreateAgreement

当前应用场景:
收取租户所有物理连接的出云流量费（白免费租户，白免费物理连接除外）；在该场景下定义的操作是，
记录租户签署的“收取出云流量费确认函”合约，并针对该租户的所有“物理连接”，更新物理连接出云流量费标识为“收取”状态"

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/agreement`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    domain_id
  --agreement.agreement_type
    required    string    body    合约类型:
    - DC_OUT_TRAFFIC_FEE_CONFIRM: 出云流量费确认函
  --agreement.url
    optional    string    body    合约url
```

## 请求示例

```bash
hcloud DC CreateAgreement --cli-profile=profileName --domain_id=value --agreement.agreement_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  agreement
    object    -
  agreement.agreement_id
    string    合约id
  agreement.agreement_status
    string    -
  agreement.agreement_type
    string    -
  agreement.domain_id
    string    domain id
  agreement.signed_time
    string    签约时间
  agreement.url
    string    -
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
