# UpdateConsistencyResult

Agent 上传一致性校验结果简报

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/consistency-result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务id
  --consistency_result.[N].dir_check
    optional    string    body    校验目录
  --consistency_result.[N].num_different_files
    optional    integer    body    差异文件数量
  --consistency_result.[N].num_target_miss_files
    optional    integer    body    目的端缺少文件数量
  --consistency_result.[N].num_target_more_files
    optional    integer    body    目的端多余文件数量
  --consistency_result.[N].num_total_files
    optional    integer    body    文件总数
```

## 请求示例

1. 执行 `hcloud SMS UpdateConsistencyResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateConsistencyResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "consistency_result": [
      {
        "dir_check": "value",
        "num_different_files": 1,
        "num_target_miss_files": 1,
        "num_target_more_files": 1,
        "num_total_files": 1
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateConsistencyResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    更新一致性校验结果成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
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
