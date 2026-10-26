# DeleteEnvironment

删除应用下的环境。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v1/applications/{{application_id}}/environments/{{environment_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
```

## 请求示例

```bash
hcloud CodeArtsDeploy DeleteEnvironment --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "140ca97e701d4c4c93c5932d5bdb32ec",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
