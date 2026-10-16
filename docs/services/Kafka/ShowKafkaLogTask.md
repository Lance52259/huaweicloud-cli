# ShowKafkaLogTask

查询日志任务。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/logs/{{log_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --log_type
    required    string    path    **参数解释**：
    日志任务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - REBALANCE：重平衡日志。
    - topic_log：Topic日志。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowKafkaLogTask --cli-profile=profileName --project_id=value --instance_id=value --log_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_response_list.[N].id
    string    **参数解释**：
    日志记录ID。
    **取值范围**：
    不涉及。
  log_response_list.[N].instance_id
    string    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **取值范围**：
    不涉及。
  log_response_list.[N].log_group_id
    string    **参数解释**：
    日志组ID。
    **取值范围**：
    不涉及。
  log_response_list.[N].log_stream_id
    string    **参数解释**：
    日志流ID。
    **取值范围**：
    不涉及。
  log_response_list.[N].dashboard_id
    string    **参数解释**：
    仪表盘ID。
    **取值范围**：
    不涉及。
  log_response_list.[N].status
    string    **参数解释**：
    状态。
    **取值范围**：
    - OPEN：开启。
    - CLOSE：关闭。
    - CLOSING：关闭中。
    - OPENING：开启中。
  log_response_list.[N].log_type
    string    **参数解释**：
    状态。
    **取值范围**：
    - REBALANCE：重平衡日志。
    - topic_log：Topic日志。
  log_response_list.[N].log_file_name
    string    **参数解释**：
    日志文件名。
    **取值范围**：
    不涉及。
  log_response_list.[N].created_at
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  log_response_list.[N].updated_at
    integer    **参数解释**：
    更新时间。   
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_response_list": [
    {
      "created_at": null,
      "dashboard_id": null,
      "id": "8abfa7b39cbbfbbb019cbd30596b3cc0",
      "instance_id": "c0dbb06c-xxxx-xxxx-xxxx-f0ee2fe223aa",
      "log_file_name": "topic.log",
      "log_group_id": null,
      "log_stream_id": null,
      "log_type": "topic_log",
      "status": "CLOSE",
      "updated_at": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
