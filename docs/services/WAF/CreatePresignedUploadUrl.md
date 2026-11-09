# CreatePresignedUploadUrl

批量获取OBS PUT预签名上传地址（前端直传图片到OBS，后端不转发二进制；逐项校验、部分成功、保序返回）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/atlases/{{atlas_id}}/images/presigned-upload-url`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --atlas_id
    required    string    path    图库ID
  --images.[N].image_name
    required    string    body    图片名称（后缀必须为jpg/jpeg/png/bmp）
  --images.[N].image_size
    required    integer    body    图片大小（字节，不超过max_image_size默认5MB）
  --images.[N].upload_content_type
    required    string    body    上传内容类型（作为Content-Type请求头纳入OBS预签名，客户端PUT上传时须用相同值）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF CreatePresignedUploadUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreatePresignedUploadUrl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "images": [
      {
        "image_name": "string",
        "image_size": 0,
        "upload_content_type": "string"
      }
    ]
  },
  "path": {
    "atlas_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF CreatePresignedUploadUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].image_name
    string    图片名称（与请求项对应，保序返回）
  results.[N].image_id
    string    后端生成的图片ID（前端PUT后用此ID加入图库）；失败时为空
  results.[N].upload_url
    string    OBS PUT预签名上传地址；失败时为空
  results.[N].expire
    integer    预签名过期时间（秒）；失败时为空
  results.[N].success
    boolean    是否成功
  results.[N].error_msg
    string    失败原因（如格式不支持/大小超限）
  results.[N].error_code
    string    失败错误码（与error_msg配套，便于请求方按错误码处理）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_code": "string",
      "error_msg": "string",
      "expire": 0,
      "image_id": "string",
      "image_name": "string",
      "success": true,
      "upload_url": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
