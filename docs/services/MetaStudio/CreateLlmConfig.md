# CreateLlmConfig

该接口用于创建大语言模型配置。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/llm-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --api_key
    required    string    body    密钥。
  --llm_url
    required    string    body    大语言模型地址。
  --name
    required    string    body    大语言模型配置名称。
  --model
    optional    string    body    model参数
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateLlmConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateLlmConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_key": "value",
    "llm_url": "value",
    "model": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateLlmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  llm_config_id
    string    大语言模型配置ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "llm_config_id": "87f7c101f727403fb018987603a3802b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
