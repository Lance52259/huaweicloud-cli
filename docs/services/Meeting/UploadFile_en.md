# UploadFile

文件上传的开放接口

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/wss/webinar/open/res/file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --file
    required    file    formData    需要上传的文件
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UploadFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UploadFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UploadFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  fileId
    string    文件Id
  imageModeration.suggestion
    string    审核情况
  imageModeration.category_suggestions.politics
    string    政治人物审核
  imageModeration.category_suggestions.terrorism
    string    暴恐内容审核
  imageModeration.category_suggestions.porn
    string    情色内容审核
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 401)

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
