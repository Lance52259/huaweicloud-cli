# UploadFile

该接口用户上传网络研讨会高级设置用的图片。图片可用于网络研讨会的封面和Logo。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/wss/webinar/open/res/file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --file
    required    file    formData    需要上传的图片文件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UploadFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UploadFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UploadFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
