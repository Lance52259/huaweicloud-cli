# CreateQuotasOrder

HSS服务创建订单订购配额，只支持包周期计费模式。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/quotas/orders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --period_num
    required    integer    body    **参数解释**：
    订购周期数
    **约束限制**:
    不涉及
    **取值范围**：
    整数类型1-1000
    **默认取值**:
    不涉及
  --period_type
    required    integer    body    **参数解释**：
    订购周期类型
    **约束限制**:
    不涉及
    **取值范围**：
    - 2 : 月
    - 3 : 年
    **默认取值**:
    不涉及
  --resource_spec_code
    required    string    body    **参数解释**：
    资源规格
    **约束限制**:
    不涉及
    **取值范围**：
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    **默认取值**:
    不涉及
  --subscription_num
    required    integer    body    **参数解释**：
    订购数量
    **约束限制**:
    不涉及
    **取值范围**：
    整数类型1-500
    **默认取值**:
    不涉及
  --is_auto_pay
    optional    boolean    body    **参数解释**：
    是否支持自动支付，true表示支持，false表示不支持
    **约束限制**:
    不涉及
    **取值范围**：
    true/false
    **默认取值**:
    false
  --is_auto_renew
    optional    boolean    body    **参数解释**：
    是否支持自动续订，true表示自动续订，false表示不自动续订
    **约束限制**:
    不涉及
    **取值范围**：
    true/false
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud HSS CreateQuotasOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateQuotasOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": 1,
    "resource_spec_code": "value",
    "subscription_num": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS CreateQuotasOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    **参数解释**：
    订单ID
    **约束限制**:
    不涉及
    **取值范围**：
    字符长度1-256
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2404171642AAAAA"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
