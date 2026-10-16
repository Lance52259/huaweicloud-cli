# ShowMeetingFile

用户查询单个会议纪要详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/sss/meeting-files/{{file_code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --file_code
    required    string    path    会议纪要文件码。
```

## 请求示例

```bash
hcloud Meeting ShowMeetingFile --cli-profile=profileName --X-Access-Token=value --file_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fileCode
    string    会议纪要文件码。
  topic
    string    文件主题。
  fileId
    string    文件Id。
  fileName
    string    文件名。
  fileSize
    integer    文件大小，单位字节。
  thumbnailFileId
    string    缩略图文件Id。
  thumbnailFileName
    string    缩略图文件名。
  thumbnailFileSize
    integer    缩略图文件大小，单位字节。
  pdfFileId
    string    pdf文件Id。
  pdfFileName
    string    pdf文件名。
  pdfFileSize
    integer    pdf文件大小，单位字节。
  fileUrl
    string    文件url。
  thumbnailUrl
    string    缩略图文件url。
  pdfUrl
    string    pdf文件url。
  creationTimestamp
    integer    文件创建时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "creationTimestamp": 1592795500847,
  "fileCode": "31531e3de7904613a2364c9e1df1fe11",
  "fileId": "5",
  "fileName": "20200622_111136_meeting_record.White.cwb",
  "fileSize": 8044,
  "fileUrl": "https://usg-sss-meeting-file-078bb3cf07ac46bf8b30ae23a0efe047.obs.cn-north-4.myhuaweicloud.com:443/8454/80f44a5dbc744804a90e254031285b64/c1217acca9c2454ca87649995cfe875d.cwb?AccessKeyId=9K64BZ4AQDLZGBBFLMQS\u0026Expires=1619076436\u0026Signature=%2Fkr7XSEECAHQF6841KG%2FKLtqsSM%3D",
  "pdfFileId": "7",
  "pdfFileName": "20200622_111136_meeting_record.White.pdf",
  "pdfFileSize": 63787,
  "pdfUrl": "https://usg-sss-meeting-file-078bb3cf07ac46bf8b30ae23a0efe047.obs.cn-north-4.myhuaweicloud.com:443/8454/80f44a5dbc744804a90e254031285b64/c1217acca9c2454ca87649995cfe875d.pdf?AccessKeyId=9K64BZ4AQDLZGBBFLMQS\u0026Expires=1619076436\u0026Signature=mttC4C6Y4Xo0GyX%2FRus2cNlU6yA%3D",
  "thumbnailFileId": "6",
  "thumbnailFileName": "20200622_111136_meeting_record.White.jpg",
  "thumbnailFileSize": 62816,
  "thumbnailUrl": "https://usg-sss-meeting-file-078bb3cf07ac46bf8b30ae23a0efe047.obs.cn-north-4.myhuaweicloud.com:443/8454/80f44a5dbc744804a90e254031285b64/c1217acca9c2454ca87649995cfe875d.jpg?AccessKeyId=9K64BZ4AQDLZGBBFLMQS\u0026Expires=1619076436\u0026Signature=NFjr33JV6jEEi31Gkk47IGNjigw%3D",
  "topic": "20200622_111136_meeting_record.White"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
