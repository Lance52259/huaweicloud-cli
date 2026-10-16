# ResizeInstancesFlavor

变更实例规格

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/flavor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --flavor_ref
    required    string    body    **参数解释**:
    规格变更的新规格的资源规格编码。参考表1中的“规格编码”列内容获取。参考查询数据库规格 - QueryingInstanceSpecifications中“spec_code”字段获取。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --cn_concurrent_resize_num
    optional    integer    body    **参数解释**:
    指定CN节点的规格变更并行数。
    调整CN节点并行变更数可以加快规格变更的过程，建议使用系统默认配置的规格。如需调整，请根据当前系统负载评估剩余CN节点业务负载变化情况，确保业务稳定性和中断时长在可接受范围内。
    **约束限制**:
    仅对独立部署形态实例生效。
    **取值范围**:
    [1, floor(总协调节点数/2)]，单批次最多变更20个协调节点。
    **默认取值**:
    1
  --dn_concurrent_resize_num
    optional    integer    body    **参数解释**:
    指定DN节点的规格变更并行数。
    调整DN节点并行变更数可以加快规格变更的过程，建议使用系统默认配置的规格。如需调整，建议根据当前系统负载评估短时间内倒换DN节点数量情况，确保业务稳定性和中断时长在可接受范围内。
    **约束限制**:
    不涉及。
    **取值范围**:
    - 当总分片数<=5时，取值范围为[1, 总分片数]。
    - 当总分片数＞5时，取值范围为[1, max(floor(分片数/2),5)]，单批次最多变更20个分片。
    
    **默认取值**:
    不指定分片并发数时，分为以下两种情况：
    - 当总分片数<=5时，默认一起变更。
    - 当总分片数＞5时，默认每次变更5个，最后一批可不足5个。
  --is_auto_pay
    optional    boolean    body    **参数解释**:
    包周期实例时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
    
    **默认取值**:
    false
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ResizeInstancesFlavor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ResizeInstancesFlavor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cn_concurrent_resize_num": 1,
    "dn_concurrent_resize_num": 1,
    "flavor_ref": "value",
    "is_auto_pay": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ResizeInstancesFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务id。按需实例时仅返回任务id。
  order_id
    string    订单id。仅变更包周期实例会返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
