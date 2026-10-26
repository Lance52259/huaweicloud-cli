# CopyApplication

复制应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/applications/{{app_id}}/duplicate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --app_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud CodeArtsDeploy CopyApplication --cli-profile=profileName --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id
    string    应用id
  result.name
    string    应用名称
  result.region
    string    局点信息
  result.is_disable
    boolean    应用是否被禁用
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "id": "a21d1951433c47a9b72cb72933d27df8",
    "is_disable": false,
    "name": "Test_Copy_92131",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
