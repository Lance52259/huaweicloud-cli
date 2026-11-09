# ReclaimSubEnterpriseAmount

企业主账号在自建平台回收给企业子账号的拨款。

如果回收的是企业子账户的信用账户，可以回收所有额度；如果回收金额大于子账户信用余额的时候，可能会导致子账户欠费，请慎重选择。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/retrieve-amount`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --amount
    required    string    body    总回收金额。 金额单位为货币标准单位，如人民币则单位为元。取值大于0且精确到小数点后2位。
  --customer_id
    required    string    body    企业子账号的客户ID。您可以调用查询企业子账号列表接口，获取响应参数“id”的返回值。
  --balance_type
    optional    string    body    账户类型： BALANCE_TYPE_DEBIT：余额账户（默认）BALANCE_TYPE_CREDIT：信用账户
  --expire_time
    optional    string    body    账户到期时间，UTC时间，格式为：2016-03-28T14:45:38Z。 暂只对信用账户有效，用于限制针对有效期到期时间等于该时间的信用账户余额进行回收。如果查询信用账户可回收余额的查询结果没有失效时间，表示永久有效，对于这种账本回收的情况无需填写。
  --trans_id
    optional    string    body    交易序列号，用于防止重复提交。 如果接口调用方不传，则企业管理微服务后台生成如果接口调用方传入，则请采用UUID保证全局唯一
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ReclaimSubEnterpriseAmount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ReclaimSubEnterpriseAmount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "amount": "10",
    "balance_type": "BALANCE_TYPE_DEBIT",
    "customer_id": "e8a*****b9c",
    "expire_time": "2020-12-31T15:59:59Z",
    "trans_id": "333333"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ReclaimSubEnterpriseAmount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
