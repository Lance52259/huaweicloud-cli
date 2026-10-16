# UpdateCouponQuotas

华为云总经销商（一级经销商）可以向云经销商（二级经销商）发放代金券额度。

一级经销商在伙伴中心向二级经销商发放代金券额度请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120206.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/coupon-quotas/indirect-partner-adjust`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indirect_partner_ids.[N]
    required    array<string>    body    云经销商ID列表。
  --quota_amount
    required    number    body    华为云总经销商向云经销商发放的代金券额度值。 单位：元。取值大于0且精确到小数点后2位。
  --quota_id
    required    string    body    华为云总经销商发放的代金券额度的ID。获取方法请参见查询优惠券额度。
```

## 请求示例

1. 执行 `hcloud BSS UpdateCouponQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS UpdateCouponQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "indirect_partner_ids": [
      {}
    ],
    "quota_amount": 1,
    "quota_id": "value"
  }
}
```

```bash
hcloud BSS UpdateCouponQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_details.[N].error_code
    string    状态码。
  error_details.[N].error_msg
    string    错误描述信息。
  error_details.[N].id
    string    出现错误的客户ID或批量处理消息的ID。
  simple_quota_infos.[N].id
    string    云经销商ID。
  simple_quota_infos.[N].quota_id
    string    分配给云经销商的代金券额度ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": [
    {
      "error_code": "",
      "error_msg": "",
      "id": "l5241b7a12695obeca8b60633560e6c"
    }
  ],
  "simple_quota_infos": [
    {
      "id": "f8231a7d11484dfaaea8b70755680c7e",
      "quota_id": "2018011615520150"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
