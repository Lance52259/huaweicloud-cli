# ListTransferTasks

本接口用于查询转储任务列表。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    需要查询的通道名称。
```

## 请求示例

```bash
hcloud DIS ListTransferTasks --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    转储任务总数。
  quota
    integer    可创建的转储任务配额。
  tasks.[N].task_name
    string    转储任务名称。
  tasks.[N].state
    string    转储任务状态。
    
    - ERROR：错误。
    - STARTING：启动中。
    - PAUSED：已停止。
    - RUNNING：运行中。
    - DELETE：已删除。
    - ABNORMAL：异常。
  tasks.[N].destination_type
    string    转储任务类型。
    
    - OBS：转储到OBS。
    - MRS：转储到MRS。
    - DLI：转储到DLI。
    - CLOUDTABLE：转储到CloudTable。
    - DWS：转储到DWS。
  tasks.[N].create_time
    integer    转储任务创建时间。
  tasks.[N].last_transfer_timestamp
    integer    转储任务最近一次转储时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "create_time": 1606554932552,
      "destination_type": "OBS",
      "last_transfer_timestamp": 1606984428612,
      "state": "RUNNING",
      "task_id": "As805BudhcH1lDs6gbn",
      "task_name": "newtask"
    }
  ],
  "total_number": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
