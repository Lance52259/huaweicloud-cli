# ExportConsistencyResults

使用该接口批量导出一致性校验结果

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/tasks/consistency-results/export`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SMS ExportConsistencyResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS ExportConsistencyResults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "task_info": [
      {
        "source_id": "value",
        "source_name": "value",
        "task_id": "value"
      }
    ]
  }
}
```

```bash
hcloud SMS ExportConsistencyResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
