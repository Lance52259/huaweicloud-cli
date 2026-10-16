# CreateFirewall

创建防火墙

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/firewall`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_info.charge_mode
    required    string    body    **参数解释**：
    计费模式
    **约束限制**：
    不涉及
    **取值范围**：
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费
    **默认取值**：
    不涉及
  --charge_info.is_auto_pay
    required    boolean    body    **参数解释**：
    是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **约束限制**：
    创建包周期时可指定
    **取值范围**：
    - true：自动支付（会自动选择折扣和优惠券进行优惠，并自动从客户账户中支付），自动支付失败会生成订单、但订单状态为“待支付”，等待客户手动支付（手动支付时，可以修改系统自动选择的折扣和优惠券）
    - false：手动支付，默认该方式。（需要客户手动去支付，客户可以选择折扣和优惠券）
    **默认取值**：
    false
  --charge_info.is_auto_renew
    required    boolean    body    **参数解释**：
    是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **约束限制**：
    创建包周期实例时可指定
    **取值范围**：
    - true，为自动续订。
    - false，为不自动续订
    **默认取值**：
    false
  --flavor.version
    required    string    body    **参数解释**：
    防火墙版本
    **约束限制**：
    “charge_mode”为“prePaid”时，支持标准版、专业版。
    “charge_mode”为“postPaid”时，仅支持专业版。
    **取值范围**：
    Standard - 标准版
    Professional - 专业版
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    防火墙名称
    约束限制：
    不涉及
    **取值范围**：
    不涉及
    默认取值：
    不涉及
  --charge_info.period_num
    optional    integer    body    **参数解释**：
    订购时间
    **约束限制**：
    “charge_mode”为“prePaid”时，“period_num”必填。
    **取值范围**：
    - 当“period_type”为“month”时，此处取值为1~9。
    - 当“period_type”为“year”时，此处取值为1~3。
    **默认取值**：
    不涉及
  --charge_info.period_type
    optional    string    body    **参数解释**：
    订购周期类型
    **约束限制**：
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围**：
    - month：包月。
    - year：包年
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    约束限制：
    不涉及
    **取值范围**：
    不涉及
    默认取值：
    0
  --flavor.extend_bandwidth
    optional    integer    body    **参数解释**：
    扩展带宽，步长为5
    **约束限制**：
    仅包周期场景下生效，当用户需要防护带宽时使用此参数。
    **取值范围**：
    0-5000
    **默认取值**：
    不涉及
  --flavor.extend_eip_count
    optional    integer    body    **参数解释**：
    扩展EIP数量
    **约束限制**：
    仅包周期场景下生效，当用户需要增加EIP防护数量时使用此参数。
    **取值范围**：
    0-2000
    **默认取值**：
    0
  --flavor.extend_vpc_count
    optional    integer    body    **参数解释**：
    扩展VPC数量
    **约束限制**：
    仅包周期场景下生效，当用户需要增加VPC防护数量时使用此参数。
    **取值范围**：
    0-100
    **默认取值**：
    不涉及
  --tags.[N].key
    optional    string    body    **参数解释**：
    资源标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --tags.[N].value
    optional    string    body    **参数解释**：
    资源标签值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW CreateFirewall --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW CreateFirewall --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "enterprise_project_id": "value",
    "flavor": {
      "extend_bandwidth": 1,
      "extend_eip_count": 1,
      "extend_vpc_count": 1,
      "version": "value"
    },
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW CreateFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    实例创建的任务id
    **取值范围**：
    不涉及
  order_id
    string    **参数解释**：
    订单号
    **取值范围**：
    不涉及
  data.name
    string    **参数解释**：
    防火墙名称
    约束限制：
    不涉及
    **取值范围**：
    不涉及
    默认取值：
    不涉及
  data.enterprise_project_id
    string    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    约束限制：
    不涉及
    **取值范围**：
    不涉及
    默认取值：
    0
  data.tags.[N].key
    string    **参数解释**：
    资源标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.tags.[N].value
    string    **参数解释**：
    资源标签值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.flavor.version
    string    **参数解释**：
    防火墙版本
    **约束限制**：
    “charge_mode”为“prePaid”时，支持标准版、专业版。
    “charge_mode”为“postPaid”时，仅支持专业版。
    **取值范围**：
    Standard - 标准版
    Professional - 专业版
    **默认取值**：
    不涉及
  data.flavor.extend_eip_count
    integer    **参数解释**：
    扩展EIP数量
    **约束限制**：
    仅包周期场景下生效，当用户需要增加EIP防护数量时使用此参数。
    **取值范围**：
    0-2000
    **默认取值**：
    0
  data.flavor.extend_bandwidth
    integer    **参数解释**：
    扩展带宽，步长为5
    **约束限制**：
    仅包周期场景下生效，当用户需要防护带宽时使用此参数。
    **取值范围**：
    0-5000
    **默认取值**：
    不涉及
  data.flavor.extend_vpc_count
    integer    **参数解释**：
    扩展VPC数量
    **约束限制**：
    仅包周期场景下生效，当用户需要增加VPC防护数量时使用此参数。
    **取值范围**：
    0-100
    **默认取值**：
    不涉及
  data.charge_info.charge_mode
    string    **参数解释**：
    计费模式
    **约束限制**：
    不涉及
    **取值范围**：
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费
    **默认取值**：
    不涉及
  data.charge_info.period_type
    string    **参数解释**：
    订购周期类型
    **约束限制**：
    “charge_mode”为“prePaid”时生效，且为必选值。
    **取值范围**：
    - month：包月。
    - year：包年
    **默认取值**：
    不涉及
  data.charge_info.period_num
    integer    **参数解释**：
    订购时间
    **约束限制**：
    “charge_mode”为“prePaid”时，“period_num”必填。
    **取值范围**：
    - 当“period_type”为“month”时，此处取值为1~9。
    - 当“period_type”为“year”时，此处取值为1~3。
    **默认取值**：
    不涉及
  data.charge_info.is_auto_renew
    boolean    **参数解释**：
    是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **约束限制**：
    创建包周期实例时可指定
    **取值范围**：
    - true，为自动续订。
    - false，为不自动续订
    **默认取值**：
    false
  data.charge_info.is_auto_pay
    boolean    **参数解释**：
    是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **约束限制**：
    创建包周期时可指定
    **取值范围**：
    - true：自动支付（会自动选择折扣和优惠券进行优惠，并自动从客户账户中支付），自动支付失败会生成订单、但订单状态为“待支付”，等待客户手动支付（手动支付时，可以修改系统自动选择的折扣和优惠券）
    - false：手动支付，默认该方式。（需要客户手动去支付，客户可以选择折扣和优惠券）
    **默认取值**：
    false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "enterprise_project_id": "0",
    "flavor": {
      "extend_bandwidth": 5000,
      "extend_eip_count": 2000,
      "extend_vpc_count": 100,
      "version": "Standard"
    },
    "name": "CFW-TEST",
    "tags": [
      {
        "key": "TagKey",
        "value": "TagVal"
      }
    ]
  },
  "job_id": "CS2403271050ZEM0L"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00100001",
  "error_msg": "系统繁忙，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
