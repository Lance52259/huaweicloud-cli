# ListClusterActions

查询集群任务详情。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/actions/{{action_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action_name
    required    string    path    **参数解释**：
    任务名称。当前仅部分任务在操作中阶段支持查看任务详情。
    **约束限制**：
    不涉及。
    **取值范围**：
    GROWING、RESIZE_FAILURE、RESTORING、RESTORING_FAILED、SNAPSHOTTING、SNAPSHOTTING_FAILED、FINE_GRAINED_RESTORING、FINE_GRAINED_RESTORING_FAILED
    **默认取值**：
    不涉及。
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterActions --cli-profile=profileName --project_id=value --action_name=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    任务详情响应体。
    **取值范围**：
    随机生成的UUID。
  action_name
    string    **参数解释**：
    任务名称，同入参字段。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    任务状态。
    **取值范围**：
    - SUCCESS：成功。
    - RUNNING：运行中。
    - WAITING：等待中。
    - FAILED：失败。
    - ROLLBACK_RUNNING：回滚运行中。
    - ROLLBACK_SUCCESS：回滚成功。
    - ROLLBACK_FAIL：回滚失败。
  cluster_name
    string    **参数解释**：
    集群名称。
    **取值范围**：
    不涉及。
  submit_time
    string    **参数解释**：
    任务提交时间。
    **取值范围**：
    不涉及。
  items.[N].item_name
    string    **参数解释**：
    任务详情子项，一级菜单。
    **取值范围**：
    不涉及。
  items.[N].sub_items.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - SUCCESS：成功。
    - RUNNING：运行中。
    - WAITING：等待中。
    - FAILED：失败。
    - ROLLBACK_RUNNING：回滚运行中。
    - ROLLBACK_SUCCESS：回滚成功。
    - ROLLBACK_FAIL：回滚失败。
  items.[N].sub_items.[N].detail
    string    **参数解释**：
    扩展信息。
    **取值范围**：
    不涉及。
  items.[N].sub_items.[N].sub_item_name
    string    **参数解释**：
    子项名称，根据请求header中的x-language字段返回对应的中/英文名称。
    **取值范围**：
    不涉及。
  items.[N].sub_items.[N].begin_time
    string    **参数解释**：
    开始时间。
    **取值范围**：
    时间格式，或null值。
  items.[N].sub_items.[N].end_time
    string    **参数解释**：
    结束时间。
    **取值范围**：
    时间格式，或null值。
  items.[N].sub_items.[N].estimated_time
    integer    **参数解释**：
    预估时间。
    **取值范围**：
    整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_name": "SNAPSHOTTING_FAILED",
  "cluster_name": "cluster_779",
  "id": "abb30649-4ab5-448f-a199-f764d2a4271d",
  "items": [
    {
      "item_name": "创建快照",
      "sub_items": [
        {
          "begin_time": "2025-05-19 09:06:18",
          "detail": "{\"progressInfo\":\"{\\\"actionEndTime\\\":\\\"2025-05-19 09:07:42\\\",\\\"failedStep\\\":\\\"INIT\\\",\\\"partialPassKeys\\\":\\\"N/A\\\",\\\"errorCode\\\":\\\"\\\",\\\"updateTime\\\":\\\"2025-05-19 09:07:43\\\",\\\"errorMsg\\\":\\\"host-172-16-13-211    SUCCESS          host-172-16-47-24     SUCCESS          host-172-16-19-132    SUCCESS          \\\",\\\"backupSize\\\":157661926,\\\"backupRate\\\":{\\\"compressRate\\\":\\\"0MB/s\\\",\\\"consumerRate\\\":\\\"0MB/s\\\",\\\"producerRate\\\":\\\"0MB/s\\\"},\\\"currentStep\\\":\\\"FINISH\\\",\\\"actionType\\\":\\\"Backup\\\",\\\"unrestoreKeys\\\":\\\"N/A\\\",\\\"progress\\\":\\\"100.00%\\\",\\\"actionStartTime\\\":\\\"2025-05-19 09:07:28\\\",\\\"priorKey\\\":\\\"N/A\\\",\\\"key\\\":\\\"20250519_090729\\\"}\"}",
          "end_time": "2025-05-19 10:06:08",
          "estimated_time": -1,
          "status": "FAILED",
          "sub_item_name": "执行备份"
        }
      ]
    }
  ],
  "status": "FAILED",
  "submit_time": "2025-05-19 09:05:10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
