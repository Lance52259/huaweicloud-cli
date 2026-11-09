# UpdateSpeed

设置迁移任务的迁移速率。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/speed-limit`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    主机迁移任务的ID
  --speed_limit.[N].end
    required    string    body    时间段结束时间，格式：XX:XX。
  --speed_limit.[N].start
    required    string    body    时间段开始时间，格式：XX:XX。
  --speed_limit.[N].over_speed_threshold
    optional    number    body    停止迁移的超速阈值。 是一个迁移速率的保护机制，超出该阈值会停止任务。它主要用于控制迁移过程中资源（特别是网络带宽）的消耗，确保系统的整体性能不受单一迁移任务影响 单位是百分比
  --speed_limit.[N].speed
    optional    integer    body    时间段的速率，0-1000的整数，单位：Mbit/s。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateSpeed --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateSpeed --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "speed_limit": [
      {
        "end": "string",
        "over_speed_threshold": 50,
        "speed": 1000,
        "start": "string"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateSpeed --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    设置迁移限速规则成功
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
