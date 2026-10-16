# ShowRecycleInstances

查询回收站实例列表。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/recycle`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud RocketMQ ShowRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  retention_days
    integer    **参数解释**：
    保留天数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~7。
    **默认取值**：
    不涉及。
  default_use_recycle
    boolean    **参数解释**：
    是否使用回收站。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用回收站。
    - false：不使用回收站。
    **默认取值**：
    不涉及。
  recycle_instances.[N].instance_id
    string    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].status
    string    **参数解释**：
    实例状态。 
    **约束限制**：
    不涉及。
    **取值范围**：
    [详细状态说明请参考[实例状态说明](hrm-api-0010.xml)。](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,cmcc,ax,srg)[详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。](tag:hcs,fcs,hcs_oemout)
    **默认取值**：
    不涉及。
  recycle_instances.[N].name
    string    **参数解释**：
    实例名称。 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].engine
    string    **参数解释**：
    消息引擎。 
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  recycle_instances.[N].in_recycle_time
    integer    **参数解释**：
    回收时间。 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].save_time
    integer    **参数解释**：
    保留时间。 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
    **取值范围**：
    1~7。
  recycle_instances.[N].auto_delete_time
    integer    **参数解释**：
    自动删除时间。 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].cost_per_hour
    number    **参数解释**：
    每小时的费用。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].error_message
    string    **参数解释**：
    错误信息。 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  recycle_instances.[N].product_id
    string    **参数解释**：
    产品ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_use_recycle": "true,",
  "recycle_instances": [
    {
      "auto_delete_time": "1763623561139,",
      "cost_per_hour": "0.0,",
      "engine": "reliability,",
      "error_message": "null,",
      "in_recycle_time": "1763450761139,",
      "instance_id": "9b6b7173-d1d8-4604-86a8-43b732715a05,",
      "name": "rocketmq-cwx1445495-001,",
      "product_id": "c6.32u128g.cluster.x86",
      "save_time": "2,",
      "status": "ERROR,"
    }
  ],
  "retention_days": "2,"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
