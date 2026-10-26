# OperateExecution

操作工单。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/executions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --execution_id
    required    string    body    工单id
  --operate_type
    required    string    body    操作类型，枚举项RESUME,TERMINATE,RETRY,SKIP_BATCH
```

## 请求示例

```bash
hcloud COC OperateExecution --cli-profile=profileName --execution_id=value --operate_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
