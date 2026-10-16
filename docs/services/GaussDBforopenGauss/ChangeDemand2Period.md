# ChangeDemand2Period

按需转包周期

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/change-charge-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_info.period_num
    required    integer    body    **参数解释**:
    周期单位数量。
    **约束限制**:
    不涉及。
    **取值范围**:
    - 当“period_type”为“month”时，取值为1~9。
    - 当“period_type”为“year”时，取值为1~3。
    
    当传入浮点型时，会自动截取为整型。
    **默认取值**:
    不涉及。
  --charge_info.period_type
    required    string    body    **参数解释**:
    周期单位类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - year：包年。
    - month：包月。
    
    **默认取值**:
    不涉及。
  --entity_ids.[N]
    required    array<string>    body    **参数解释**:
    需要转成包周期计费模式的实例ID列表。
    **约束限制**:
    不涉及。
  --charge_info.is_auto_pay
    optional    boolean    body    **参数解释**:
    是否自动支付。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：自动支付。
    - false：手动支付。
    
    **默认取值**:
    false
  --charge_info.is_auto_renew
    optional    boolean    body    **参数解释**:
    是否自动续费。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：自动续订。
    - false：不自动续订。
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ChangeDemand2Period --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ChangeDemand2Period --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_info": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "entity_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ChangeDemand2Period --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_ids.[N]
    array<string>    **参数解释**:
    订单ID的集合。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_ids": [
    "CS2205191100OWHLL"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
