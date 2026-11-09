# ListSubCustomerBudget

功能描述：批量查询客户预算

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/budget/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --customer_ids.[N]
    required    array<string>    body    |参数名称：客户ID列表| |参数的约束及描述：必填，最大支持100个客户ID，如果其中有存在不是该伙伴的客户ID或者其中有存在与该伙伴不是转售关联类型的客户ID，在响应中不返回该客户信息。|
  --indirect_partner_id
    optional    string    body    |参数名称：云经销商ID| |参数约束及描述：非必填，范围限制:0-64，如果需要查询云经销商的子客户列表，必须携带该字段。除此之外，此参数不做处理。|
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL ListSubCustomerBudget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListSubCustomerBudget --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "customer_ids": [
      {}
    ],
    "indirect_partner_id": "dc*******78797a"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL ListSubCustomerBudget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  measure_id
    integer    |参数名称：金额单位。||参数的约束及描述：非必填参数|
  currency
    string    |参数名称：货币，CNY：人民币，USD：美元||参数的约束及描述：非必填参数|
  budget_infos.[N].customer_id
    string    |参数名称：客户账号ID||参数的约束及描述：必填参数，范围限制:1-64|
  budget_infos.[N].budget_amount
    number    |参数名称：初始预算金额。| |参数的约束及描述：非必填，初始预算金额。|
  budget_infos.[N].used_amount
    number    |参数名称：已经使用的预算。| |参数的约束及描述：已经使用的预算。非必填，该预算存在一定的时延和误差。|
  budget_infos.[N].budget_type
    string    |参数名称：预算模式| |参数的约束及描述：MONTHLY 月度预算 PACKAGE 一次性预算|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "budget_infos": [
    {
      "budget_amount": 50,
      "budget_type": "MONTHLY",
      "customer_id": "065024********e90f44c01cbccfa280",
      "used_amount": 10
    }
  ],
  "currency": "USD",
  "measure_id": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
