# ExportConsistencyResults

使用该接口批量导出一致性校验结果

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/consistency-results/export`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    中英文选择。当前仅支持英文。
  --task_info.[N].source_id
    optional    string    body    源端ID
  --task_info.[N].source_name
    optional    string    body    源端名称
  --task_info.[N].task_id
    optional    string    body    任务ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS ExportConsistencyResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS ExportConsistencyResults --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "task_info": [
      {
        "source_id": "string",
        "source_name": "string",
        "task_id": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS ExportConsistencyResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        OK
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
