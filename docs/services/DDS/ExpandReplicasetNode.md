# ExpandReplicasetNode

扩容指定副本集实例的节点数量

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replicaset-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --num
    required    integer    body    **参数解释：**
    副本集节点扩容个数。
    **约束限制：**
    副本集有3个节点时，可以扩容2/4个节点，副本集有5个节点时，只能扩容2个。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_auto_pay
    optional    boolean    body    **参数解释：**
    变更包年包月实例规格时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    **约束限制：**
    - 对于降低规格场景，该字段无效。
    - 对于扩大规格场景：
      true，表示自动从账户中支付。
      false，表示手动从账户中支付，默认为该方式。
    **取值范围：**
    true和false。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DDS ExpandReplicasetNode --cli-profile=profileName --project_id=value --instance_id=value --num=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释：**
    任务ID，仅按需实例返回该参数。
    **取值范围：**
    不涉及。
  order_id
    string    **参数解释：**
    订单ID，仅包周期实例返回该参数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
