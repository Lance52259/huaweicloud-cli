# ShowKafkaRebalanceLog

查询Kafka实例重平衡日志详情。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/log/rebalance-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud Kafka ShowKafkaRebalanceLog --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    日志ID。
    **取值范围**：
    不涉及。
  instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    重平衡日志状态。
    **取值范围**：
    - OPEN：已开启重平衡日志。
    - CLOSE：已关闭重平衡日志。
    - OPENING：重平衡日志开启中。
    - CLOSING：重平衡日志关闭中。
  log_stream_id
    string    **参数解释**：
    日志流ID。
    **取值范围**：
    不涉及。
  log_group_id
    string    **参数解释**：
    日志组ID。
    **取值范围**：
    不涉及。
  dashboard_id
    string    **参数解释**：
    看板ID。
    **取值范围**：
    不涉及。
  log_type
    string    **参数解释**：
    日志类型。
    **取值范围**：
    不涉及。
  log_file_name
    string    **参数解释**：
    日志文件名称。
    **取值范围**：
    不涉及。
  created_at
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  updated_at
    integer    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1724918488060,
  "dashboard_id": null,
  "id": "b430433d91233c4901919d27719d0a72",
  "instance_id": "2150dbb7-41a1-4265-9470-92ffd8790079",
  "log_file_name": "coordinator.log",
  "log_group_id": "d2388290-d99b-4903-9436-6d98aea40faf",
  "log_stream_id": "2150dbb7-41a1-4265-9470-92ffd8790079",
  "log_type": "REBALANCE",
  "status": "OPEN",
  "updated_at": 1724918488060
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMS.00400800",
  "error_message": "Invalid parameters in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
