# UpdateBandwidthPackage

更新带宽包实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --bandwidth_package.bandwidth
    optional    integer    body    带宽包实例中的带宽值。
  --bandwidth_package.billing_mode
    optional    integer    body    带宽包实例在大陆站或国际站的计费方式：
    - 1：大陆站包周期
    - 2：国际站包周期
    - 5：大陆站按95方式计费
    - 6：国际站按95方式计费
  --bandwidth_package.description
    optional    string    body    实例描述。不支持 <>。
  --bandwidth_package.name
    optional    string    body    实例名称。
  --bandwidth_package.prepaid_options.is_auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付；
    true：自动支付；
    false：不自动支付。
    自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
  --bandwidth_package.prepaid_options.is_auto_renew
    optional    boolean    body    是否自动续订；
    true：自动续订
    false：不自动续订
  --bandwidth_package.prepaid_options.period_num
    optional    integer    body    订购周期数，取值会随运营策略变化。
    period_type为month时，为[1,9]，
    period_type为year时，为[1,3]
  --bandwidth_package.prepaid_options.period_type
    optional    string    body    订购周期类型，当前支持包月和包年：
    month：月；
    year：年；
  --bandwidth_package.prepaid_options.promotion_info
    optional    string    body    促销信息。
    console传，云服务直接透传给订购接口。用户侧api文档不可见该字段。
```

## 请求示例

1. 执行 `hcloud CC UpdateBandwidthPackage/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC UpdateBandwidthPackage/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_package": {
      "bandwidth": 1,
      "billing_mode": 1,
      "description": "value",
      "name": "value",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value",
        "promotion_info": "value"
      }
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC UpdateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 10,
    "billing_mode": "5",
    "charge_mode": "bandwidth",
    "created_at": "2023-09-20T08:37:15Z",
    "description": "",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXXXX",
    "interflow_mode": "Area",
    "local_area_id": "Chinese-Mainland",
    "name": "test_bwp_name",
    "order_id": "",
    "product_id": "",
    "project_id": "XXX",
    "remote_area_id": "Chinese-Mainland",
    "resource_id": "",
    "resource_type": "",
    "spec_code": "bandwidth.cmtocm",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T09:20:15Z"
  },
  "request_id": "d58cc011274d4702642f71318e3e488c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
