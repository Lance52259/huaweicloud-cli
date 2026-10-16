# ChangeLoadbalancerChargeMode

负载均衡器计费模式变更，当前支持的计费模式变更为：
1. 按需计费转包周期计费。
2. 按需按规格计费转按需按使用量计费。
3. 按需按使用量计费转按需按规格计费。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    required    string    body    **参数解释**：计费模式。
    
    **约束限制**：不涉及
    
    **取值范围**：仅支持设置为'prepaid'-包周期计费。
    
    **默认取值**：不涉及
  --loadbalancer_ids.[N]
    required    array<string>    body    **参数解释**：需要修改计费类型的负载均衡器ID列表。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pay_type
    optional    string    body    **参数解释**：用户付费方式。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - postpaid: 按需计费（先用后付）
    - prepaid: 包周期计费（先付后用）
    
    **默认取值**：不涉及
    
    注：不传入该字段时，charge_mode字段仅支持prepaid，用于按需转包周期的后向兼容。
  --prepaid_options.auto_pay
    optional    boolean    body    **参数解释**：下单订购后，是否自动从客户的账户中支付。
    
    **约束限制**：自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
    
    **取值范围**：
    - true：自动支付。
    - false：不自动支付。
    
    **默认取值**：false
  --prepaid_options.auto_renew
    optional    boolean    body    **参数解释**：是否自动续订。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：自动续订。
    - false：不自动续订。
    
    **默认取值**：false
  --prepaid_options.cloud_service_console_url
    optional    string    body    **参数解释**：云服务引导URL。 订购订单支付完成后，支付成功的页面嵌入该url的内容。
    console传，用户侧api文档不可见该字段。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --prepaid_options.include_publicip
    optional    boolean    body    **参数解释**：是否连同独享按带宽计费的弹性公网IP一起转包周期。
    弹性公网IP转包周期之后可以单独解绑、绑定到其他实例和删除EIP。
    
    **约束限制**：只有独享且按带宽计费的弹性公网IP才被允许转包周期。
    
    **取值范围**：
    - true：连同EIP一起转包周期。
    - false：仅转ELB，不转EIP。
    
    **默认取值**：false
  --prepaid_options.period_num
    optional    integer    body    **参数解释**：订购周期数，取值会随运营策略变化。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - period_type为month时，为[1,9]
    - period_type为year时，为[1,3]
    
    **默认取值**：1
  --prepaid_options.period_type
    optional    string    body    **参数解释**：订购周期类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - month：月
    - year：年
    
    **默认取值**：month
  --prepaid_options.publicip_ids.[N]
    optional    array<string>    body    **参数解释**：需要一起按需转包的弹性公网IP的ID。
    
    **约束限制**：
    - 若include_publicip为false，不能指定该字段。
    - 若include_publicip为true，该字段为未指定时，表示所有绑定的v4 eip都需要一起转包周期。
    - 若include_publicip为true，该字段列表非空，表示只将指定的v4 eip转包。
    - 若include_publicip为true，该字段列表为空，表示不指定任一eip转包，与include_publicip为false等效。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ChangeLoadbalancerChargeMode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ChangeLoadbalancerChargeMode/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_mode": "value",
    "loadbalancer_ids": [
      {}
    ],
    "pay_type": "value",
    "prepaid_options": {
      "auto_pay": true,
      "auto_renew": true,
      "cloud_service_console_url": "value",
      "include_publicip": true,
      "period_num": 1,
      "period_type": "value",
      "publicip_ids": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB ChangeLoadbalancerChargeMode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eip_id_list.[N]
    array<string>    **参数解释**：转包周期下单成功的EIP ID列表。
    
    **取值范围**：不涉及
  loadbalancer_id_list.[N]
    array<string>    **参数解释**：转包周期下单成功的LB ID列表。
    
    **取值范围**：不涉及
  order_id
    string    **参数解释**：转包周期订单号。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancer_id_list": [
    "04a50d72-8b7c-44f7-9d9a-ea0a81b39abd"
  ],
  "order_id": "CS2209131439AUB2T",
  "request_id": "53443694b0ac85460063a622630a5e95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
