# ShowDiagnosisReport

查询实例诊断报告。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/diagnosis/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --report_id
    required    string    path    **参数解释**：
    报告ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowDiagnosisReport --cli-profile=profileName --project_id=value --engine=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_id
    string    **参数解释**：
    报告ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  group_name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  consumer_nums
    integer    **参数解释**：
    消费者数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  status
    string    **参数解释**：
    状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - diagnosing：诊断中。
    - failed：诊断失败。
    - deleted：手动删除。
    - finished：诊断完成。
    - normal：诊断结果正常。
    - abnormal：诊断结果异常。
    **默认取值**：
    不涉及。
  created_at
    integer    **参数解释**：
    生成时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  abnormal_item_sum
    integer    **参数解释**：
    异常项数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  faulted_node_sum
    integer    **参数解释**：
    异常节点数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  online
    boolean    **参数解释**：
    是否在线。
    **取值范围**：
    - True：在线。
    - False：不在线。
  message_accumulation
    integer    **参数解释**：
    消息堆积数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  subscription_consistency
    boolean    **参数解释**：
    订阅一致性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - True：订阅关系一致。
    - False：订阅关系不一致。
    **默认取值**：
    不涉及。
  duplicate_client_id
    boolean    **参数解释**：
    是否存在重复的客户端ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    - True：存在重复的客户端ID。
    - False：不存在重复的客户端ID。
    **默认取值**：
    不涉及。
  different_consumer_type
    boolean    **参数解释**：
    是否存在不一致的消费类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - True：存在不一致的消费类型。
    - False：不存在不一致的消费类型。
    **默认取值**：
    不涉及。
  subscriptions.[N].topic_name
    string    **参数解释**：
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  subscriptions.[N].consumers_in_tags.[N].consumers.[N]
    array<string>    **参数解释**：
    消费者列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  subscriptions.[N].consumers_in_tags.[N].tag_name
    string    **参数解释**：
    标签名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].node_id
    string    **参数解释**：
    节点ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].is_faulted
    boolean    **参数解释**：
    是否故障。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：故障
    - false：没有故障。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].abnormal_item_sum
    integer    **参数解释**：
    异常项总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].message_accumulation
    integer    **参数解释**：
    消息堆积数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].dead_lock
    boolean    **参数解释**：
    是否为死锁。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是死锁。
    - false：不是死锁。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].deadlock_thread
    string    **参数解释**：
    死锁线程。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].stack_id
    string    **参数解释**：
    线程ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].is_pop
    boolean    **参数解释**：
    是否为pop消费模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是pop消费模式。
    - false：不是pop消费模式。
    **默认取值**：
    不涉及。
  diagnosis_node_report_list.[N].consume_type
    string    **参数解释**：
    消费类型。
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
  "abnormal_item_sum": 1,
  "consumer_nums": 0,
  "created_at": 1748402725731,
  "diagnosis_node_report_list": [],
  "different_consumer_type": false,
  "duplicate_client_id": false,
  "faulted_node_sum": 0,
  "group_name": "test",
  "message_accumulation": 0,
  "online": false,
  "report_id": "3019dd35-361c-4631-a8d8-3578c0a7d102",
  "status": "finished",
  "subscription_consistency": true,
  "subscriptions": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
