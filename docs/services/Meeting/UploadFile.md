# UploadFile

该接口用户上传网络研讨会高级设置用的图片。图片可用于网络研讨会的封面和Logo。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/wss/webinar/open/res/file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --file
    required    file    formData    需要上传的图片文件。
```

## 请求示例

1. 执行 `hcloud Meeting UploadFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UploadFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

```bash
hcloud Meeting UploadFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fileId
    string    文件Id。
  imageModeration.suggestion
    string    审核情况。
  imageModeration.category_suggestions.politics
    string    政治人物审核。
  imageModeration.category_suggestions.terrorism
    string    暴恐内容审核。
  imageModeration.category_suggestions.porn
    string    情色内容审核。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fileId": "16868728f90245ac9a267116a1f28ed0",
  "imageModeration": {
    "category_suggestions": {
      "politics": "pass",
      "porn": "pass",
      "terrorism": "pass"
    },
    "suggestion": "pass"
  },
  "url": "https://obs-bucket-name.obs.huaweicloud.com/12345/16868728f90245ac9a267116a1f28ed0.jpg?AccessKeyId=ACCESSKEY\u0026Expires=1100555555\u0026Signature=eAtIu7FEj%2BgEI/HFAXsD4no6ldE%3D"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
