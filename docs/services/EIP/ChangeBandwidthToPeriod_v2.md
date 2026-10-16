# ChangeBandwidthToPeriod

租户按需转包接口。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/bandwidths/change-to-period`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_ids.[N]
    required    array<string>    body    待按需转包带宽列表
  --extendParam.charge_mode
    optional    string    body    功能说明：付费方式（预付费、按需付费；预付费，即包周期付费）
     取值范围：
     prePaid -预付费，即包年包月；
     postPaid-后付费，即按需付费；
     后付费的场景下，extendParam的其他字段都会被忽略。
  --extendParam.is_auto_pay
    optional    boolean    body    功能说明：下单订购后，是否自动从客户的账户中支付
     取值范围：
     true：自动支付，从账户余额自动扣费
     false：只提交订单不支付，需要客户手动去支付
     约束：自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
  --extendParam.is_auto_renew
    optional    boolean    body    功能说明：是否自动续订
     取值范围：
     false：不自动续订
     true：自动续订
     约束：到期后，默认自动续订1个月（自动续订时间后续可能会变化），详情可联系客服咨询。
  --extendParam.period_num
    optional    integer    body    功能说明：订购周期数
     取值范围：(后续会随运营策略变化)
     period_type为month时，为[1,9]
     period_type为year时，为[1,3]
     约束：同period_type约束。
  --extendParam.period_type
    optional    string    body    功能说明：订购资源的周期类型（包年、包月等）
     取值范围：
     month-月
     year-年
     约束：如果用包周期共享带宽创建时（即携带共享带宽id创建弹性公网IP）此字段可不填。付费方式是预付费且不是使用共享带宽创建IP时，该字段必选；
     使用共享带宽创建IP时，带宽资源到期时间与IP的到期时间相同。
```

## 请求示例

1. 执行 `hcloud EIP ChangeBandwidthToPeriod/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ChangeBandwidthToPeriod/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_ids": [
      {}
    ],
    "extendParam": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP ChangeBandwidthToPeriod/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth_ids.[N]
    array<string>    转包带宽列表
  order_id
    string    订单ID
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_ids": [
    "fe2a11c7-c880-49f7-b1e0-e151df2cc836"
  ],
  "order_id": "CS2212141741L0QZG",
  "request_id": "8bcadb5d-1bf4-42e8-909f-1606ecf781ce"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
