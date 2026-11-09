# GetFeatureStatusV5

该接口可以用于获取此账号的功能状态。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/features/{{feature_name}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --feature_name
    required    string    path    功能特征的唯一名称。
```

## 请求示例

```bash
hcloud IAM GetFeatureStatusV5/v5 --cli-profile=profileName --feature_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  feature_status
    string    功能状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "feature_status": "on"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
