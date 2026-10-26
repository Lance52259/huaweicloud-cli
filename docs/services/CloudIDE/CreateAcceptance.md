# CreateAcceptance

create a acceptance

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/code-generation/acceptance`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --request_id
    required    string    body    request_id
  --task_id
    required    integer    body    task_id
```

## 请求示例

```bash
hcloud CloudIDE CreateAcceptance --cli-profile=profileName --request_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  acceptance_id
    integer    acceptance_id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "acceptance_id": "12"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
