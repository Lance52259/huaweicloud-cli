# GenerateOpsMultimodalUploadUrl

该接口用于生成OBS预签名上传链接和对应的OBS路径，供用户上传多模态文件（如PPT等）。
用户使用返回的上传链接将文件上传至OBS后，可在细粒度评估接口中传入OBS路径进行评估。
**约束限制：**
- 同一用户未使用的上传链接数量上限为5个。
- 上传链接有效期为15分钟。
- 单个文件大小上限100MB。
- file_suffix仅支持ppt和pptx。
**典型应用场景：**
用户在使用PPT整体质量评估器进行评估前，先调用该接口获取上传地址，将PPT文件上传至OBS，然后在细粒度评估接口中传入OBS路径完成评估。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-multimodal-upload-url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file_hash
    required    string    body    **参数解释：**
    文件的SHA256哈希值，用于OBS上传校验。
    **约束限制：**
    必须为有效的SHA256哈希值。
    **取值范围：**
    64位十六进制字符串。
    **默认取值：**
    不涉及。
  --file_suffix
    required    string    body    **参数解释：**
    文件后缀名，用于生成OBS对象名。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    由英文字母及点(.)组成的字符串，长度为0~20个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts GenerateOpsMultimodalUploadUrl --cli-profile=profileName --file_hash=value --file_suffix=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  upload_url
    string    **参数解释：**
    OBS预签名上传链接，用户使用该链接上传多模态文件。
    **约束限制：**
    有效期为15分钟。
    **取值范围：**
    HTTPS URL字符串。
    **默认取值：**
    不涉及。
  obs_path
    string    **参数解释：**
    OBS对象路径，评估时传入此路径。
    **约束限制：**
    格式为{uuid}.{suffix}。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "obs_path": "550e8400-e29b-41d4-a716-446655440000.pptx",
  "upload_url": "https://obs.*.com/..."
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.10004001",
  "error_msg": "file_suffix is required"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.100004010",
  "error_msg": "unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AgentArts.100004030",
  "error_msg": "forbidden"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.10004291",
  "error_msg": "the number of unused upload URLs has reached the limit (5), please use existing URLs first or wait for expiration"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03500001",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
