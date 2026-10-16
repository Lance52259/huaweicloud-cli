# ClaimEnterpriseMultiAccountCoupon

企业主账号在自建平台向企业子账号拨款优惠券。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   仅支持华为发放的测试类、商务类、活动类代金券。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/transfer-coupon`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --amount
    required    string    body    总划拨金额。单位为元。 单位：元。取值大于0且精确到小数点后2位。
  --coupon_id
    required    string    body    优惠券ID。您可以调用查询企业主账号可拨款优惠券列表接口，获取响应参数“coupon_id”的返回值。
  --customer_id
    required    string    body    企业子账号的客户ID。您可以调用查询企业子账号列表接口，获取响应参数“id”的返回值。
  --trans_id
    optional    string    body    交易序列号，用于防止重复提交。 如果接口调用方不传此参数的值，则系统自动生成。如果接口调用方传入此参数的值，请采用UUID保证全局唯一。 此参数不携带或携带值为null或携带值为空串时，由系统自动生成。
```

## 请求示例

1. 执行 `hcloud BSS ClaimEnterpriseMultiAccountCoupon --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ClaimEnterpriseMultiAccountCoupon --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "amount": "value",
    "coupon_id": "value",
    "customer_id": "value",
    "trans_id": "value"
  }
}
```

```bash
hcloud BSS ClaimEnterpriseMultiAccountCoupon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sub_coupon_id
    string    |参数名称：实际回收金额。| |参数的约束及描述：成功时返回|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sub_coupon_id": "CP19092406014086E2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
