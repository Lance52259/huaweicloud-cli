# DeletePendingAggregationRequest

删除聚合器帐号中挂起的授权请求。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`DELETE /v1/resource-manager/domains/{{domain_id}}/aggregators/pending-aggregation-request/{{requester_account_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --requester_account_id
    required    string    path    请求聚合数据的帐号ID。
```

## 请求示例

```bash
hcloud Config DeletePendingAggregationRequest --cli-profile=profileName --domain_id=value --requester_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
