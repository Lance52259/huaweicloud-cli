# RunGetFileTranslationResult

该接口用于获取文档翻译识别状态以及临时url，临时url可以用与获取翻译后的文档，每个临时url有效期为十分钟。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/machine-translation/file-translation/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    文档翻译任务标识符。通过文档翻译接口获取。
```

## 请求示例

```bash
hcloud NLP RunGetFileTranslationResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "FINISHED",
  "url": "https://****.obs.****.huawei.com:443/****?AccessKeyId=****\u0026Expires=****\u0026Signature=*****"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
