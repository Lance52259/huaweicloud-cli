# ReclaimEnterpriseMultiAccountCoupon

企业主账号在自建平台回收给企业子账号的拨款优惠券。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   仅支持华为发放的测试类、商务类、活动类代金券。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/retrieve-coupon`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --coupon_id
    required    string    body    优惠券ID。您可以调用查询企业子账号可回收优惠券列表接口，获取响应参数“coupon_id”的返回值。
  --customer_id
    required    string    body    企业子账号的客户ID。您可以调用查询企业子账号列表接口，获取响应参数“id”的返回值。
  --sub_coupon_id
    required    string    body    子优惠券ID。您可以调用查询企业子账号可回收优惠券列表接口，获取响应参数“sub_coupon_id”的返回值。
  --trans_id
    optional    string    body    交易序列号，用于防止重复提交。 如果接口调用方不传，则企业管理微服务后台生成如果接口调用方传入，则请采用UUID保证全局唯一 此参数不携带或携带值为null或携带值为空串时，由系统自动生成。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ReclaimEnterpriseMultiAccountCoupon --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ReclaimEnterpriseMultiAccountCoupon --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "coupon_id": "CP19092406014086E2",
    "customer_id": "e8a*****b9c",
    "sub_coupon_id": "CP19092406014086E1",
    "trans_id": "333333"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ReclaimEnterpriseMultiAccountCoupon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  real_retrieve_amout
    string    |参数名称：实际回收金额。| |参数的约束及描述：成功时返回|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
