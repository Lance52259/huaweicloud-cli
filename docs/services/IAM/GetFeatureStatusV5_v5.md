# GetFeatureStatusV5

该接口可以用于获取此账号的功能状态。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/features/{{feature_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --feature_name
    required    string    path    功能特征的唯一名称。
```

## 请求示例

```bash
hcloud IAM GetFeatureStatusV5/v5 --cli-profile=profileName --feature_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "feature_status": "on"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
