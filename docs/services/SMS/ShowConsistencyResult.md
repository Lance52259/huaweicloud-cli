# ShowConsistencyResult

获取一致性校验结果简报

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks/{{task_id}}/consistency-result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务id
```

## 请求示例

```bash
hcloud SMS ShowConsistencyResult --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_list.[N]
    array<string>    一致性校验结果列表
  task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_list": [
    {
      "check_result": "success",
      "consistency_result": [
        {
          "dir_check": "/root/sync",
          "num_different_files": 0,
          "num_target_miss_files": 0,
          "num_target_more_files": 0,
          "num_total_files": 1
        }
      ],
      "finished_time": 1736854315000
    }
  ],
  "task_id": "7861c7ab-06c0-4b23-a350-00e5ed361fbb"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
