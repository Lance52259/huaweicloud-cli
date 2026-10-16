# UpdateNetworkCheckInfo

Agent 上报网络检测相关的信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/{{task_id}}/update-network-check-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务id
  --cpu_usage
    required    number    body    CPU占用率（%）
  --evaluation_result
    required    string    body    评估结果
  --loss_percentage
    required    number    body    丢包率（%）
  --mem_usage
    required    number    body    内存占用率（%）
  --migration_speed
    required    number    body    带宽速率（Mbit/s）
  --network_delay
    required    number    body    网络时延（ms）
  --network_jitter
    required    number    body    网络抖动（ms）
  --destination_connectivity
    optional    boolean    body    目的端连通性
  --domain_connectivity
    optional    boolean    body    域名连通性
```

## 请求示例

1. 执行 `hcloud SMS UpdateNetworkCheckInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateNetworkCheckInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cpu_usage": 1,
    "destination_connectivity": true,
    "domain_connectivity": true,
    "evaluation_result": "value",
    "loss_percentage": 1,
    "mem_usage": 1,
    "migration_speed": 1,
    "network_delay": 1,
    "network_jitter": 1
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateNetworkCheckInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
