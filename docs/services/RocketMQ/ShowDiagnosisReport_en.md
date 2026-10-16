# ShowDiagnosisReport

This API is used to query an instance diagnosis report.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/diagnosis/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  --report_id
    required    string    path    **Definition**:
    Report ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowDiagnosisReport --cli-profile=profileName --project_id=value --engine=value --report_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  report_id
    string    **Definition**
    Report ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  group_name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  consumer_nums
    integer    **Definition**
    Number of consumers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    string    **Definition**
    Status.
    **Constraints**
    N/A
    **Range**
    - **diagnosing**
    - **failed**
    - **deleted** (manually)
    - **finished**
    - **normal**: No problems found.
    - **abnormal**: Problems found.
    **Default Value**
    N/A
  created_at
    integer    **Definition**
    Generation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  abnormal_item_sum
    integer    **Definition**
    Number of abnormal items.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  faulted_node_sum
    integer    **Definition**
    Number of abnormal nodes.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  online
    boolean    **Definition**
    Online or not.
    **Range**
    - **True**: online
    - **False**: not online
  message_accumulation
    integer    **Definition**
    Number of stacked messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subscription_consistency
    boolean    **Definition**
    Subscription consistency.
    **Constraints**
    N/A
    **Range**
    - **True**: The subscription relationship is consistent.
    - **False**: The subscription relationship is inconsistent.
    **Default Value**
    N/A
  duplicate_client_id
    boolean    **Definition**
    Whether there are duplicate client IDs.
    **Constraints**
    N/A
    **Range**
    - **True**: Yes
    - **False**: No
    **Default Value**
    N/A
  different_consumer_type
    boolean    **Definition**
    Whether there are inconsistent consumption types.
    **Constraints**
    N/A
    **Range**
    - **True**: Yes
    - **False**: No
    **Default Value**
    N/A
  subscriptions.[N].topic_name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subscriptions.[N].consumers_in_tags.[N].consumers.[N]
    array<string>    **Definition**
    Consumer list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subscriptions.[N].consumers_in_tags.[N].tag_name
    string    **Definition**
    Tag name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].node_id
    string    **Definition**
    Node ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].is_faulted
    boolean    **Definition**
    Whether a node is faulty.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].abnormal_item_sum
    integer    **Definition**
    Total number of exceptions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].message_accumulation
    integer    **Definition**
    Number of stacked messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].dead_lock
    boolean    **Definition**
    Whether a deadlock occurs.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].deadlock_thread
    string    **Definition**
    Deadlock thread.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].stack_id
    string    **Definition**
    Thread ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].is_pop
    boolean    **Definition**
    Whether pop consumption is used.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  diagnosis_node_report_list.[N].consume_type
    string    **Definition**
    Consumption type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
