# ConfirmImageUpload

确认水印图片上传状态。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/watermark/status/uploaded`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --id
    required    string    body    水印配置模板id。
  --status
    required    string    body    水印上传状态。
```

## 请求示例

```bash
hcloud VOD ConfirmImageUpload --cli-profile=profileName --project_id=value --id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    水印配置模板id<br/>
  image_url
    string    水印图片的下载url<br/>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "2305739f855413a84af9e6ad6e2b21be",
  "image_url": "https://vod-bucket-26-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/05ab5cef408026f22f62c018de60cf2e/a52ba84366abebb4c4614e1b16973549/watermark.png?AWSAccessKeyId=MZH0LUL329N1SSXNB3S4\u0026Expires=1625479312\u0026Signature=eF9ERWN5QwuZFUfPdoddHW64Vro%3D"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
