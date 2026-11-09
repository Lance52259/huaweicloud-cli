# UpdateNetworkCheckInfo

Agent 上报网络检测相关的信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/{{task_id}}/update-network-check-info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateNetworkCheckInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateNetworkCheckInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cpu_usage": 30,
    "destination_connectivity": true,
    "domain_connectivity": true,
    "evaluation_result": "1:1:1",
    "loss_percentage": 0,
    "mem_usage": 20,
    "migration_speed": 500,
    "network_delay": 20,
    "network_jitter": 10
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateNetworkCheckInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
