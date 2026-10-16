# ReclaimCouponQuotas

华为云总经销商（一级经销商）可以回收已发放给云经销商（二级经销商）的代金券额度。

一级经销商在伙伴中心回收已发放给二级经销商的代金券额度请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120206.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/coupon-quotas/indirect-partner-reclaim`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --quota_ids.[N]
    required    array<string>    body    被回收的云经销商的代金券额度ID。获取方法请参见查询优惠券额度。
  --remark
    optional    string    body    回收时的备注。 此参数不携带或携带值为null时，不赋值；携带值为空串时，赋值空串。
```

## 请求示例

1. 执行 `hcloud BSS ReclaimCouponQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ReclaimCouponQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "quota_ids": [
      {}
    ],
    "remark": "value"
  }
}
```

```bash
hcloud BSS ReclaimCouponQuotas --cli-profile=profileName --cli-jsonInput=request.json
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
  simple_quota_infos.[N].quota_id
    string    被回收的云经销商的代金券额度ID。
  simple_quota_infos.[N].quota_balance
    number    被回收额度后的代金券额度余额。单位：元。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_details": [],
  "simple_quota_infos": [
    {
      "quota_balance": "100",
      "quota_id": "2020061902584509"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
