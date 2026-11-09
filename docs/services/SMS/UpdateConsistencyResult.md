# UpdateConsistencyResult

Agent 上传一致性校验结果简报

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/{{task_id}}/consistency-result`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateConsistencyResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateConsistencyResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "consistency_result": [
      {
        "dir_check": "string",
        "num_different_files": 0,
        "num_target_miss_files": 0,
        "num_target_more_files": 0,
        "num_total_files": 0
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
hcloud SMS UpdateConsistencyResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    更新一致性校验结果成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{}"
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
