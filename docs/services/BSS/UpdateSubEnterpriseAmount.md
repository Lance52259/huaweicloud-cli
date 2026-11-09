# UpdateSubEnterpriseAmount

企业主账号在自建平台向企业子账号拨款。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/transfer-amount`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --amount
    required    string    body    现金账户总划拨金额。 单位：元。取值大于0且精确到小数点后2位。
  --customer_id
    required    string    body    企业子账号的客户ID。您可以调用查询企业子账号列表接口，获取响应参数“id”的返回值。
  --balance_type
    optional    string    body    账户类型： BALANCE_TYPE_DEBIT：余额账户（默认）BALANCE_TYPE_CREDIT：信用账户
  --expire_time
    optional    string    body    账户到期时间，UTC时间，格式为：2016-03-28T14:45:38Z。 只对信用账户有效，用于限制针对有效期到期时间等于该时间的信用账户余额进行拨款，精确到秒。如果查询信用账户可拨款余额的查询结果没有失效时间，表示永久有效，对于这种账本拨款的情况无需填写。
  --trans_id
    optional    string    body    交易序列号，用于防止重复提交。 如果接口调用方不传此参数的值，则系统自动生成。如果接口调用方传入此参数的值，请采用UUID保证全局唯一。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS UpdateSubEnterpriseAmount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS UpdateSubEnterpriseAmount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "amount": "100",
    "balance_type": "BALANCE_TYPE_DEBIT",
    "customer_id": "06a29ceaae80d2400fc0c01027684d40",
    "expire_time": "2020-05-28T14:45:38Z",
    "trans_id": "2020042401"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS UpdateSubEnterpriseAmount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
