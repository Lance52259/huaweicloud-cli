# ShowMeetingFile

This API is used to query the details about a meeting minutes file.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/meeting-files/{{file_code}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --file_code
    required    string    path    Code of a meeting minutes file.
```

## Examples

```bash
hcloud Meeting ShowMeetingFile --cli-profile=profileName --X-Access-Token=value --file_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  fileCode
    string    Code of a meeting minutes file.
  topic
    string    File subject.
  fileId
    string    File ID.
  fileName
    string    File name.
  fileSize
    integer    File size, in bytes.
  thumbnailFileId
    string    Thumbnail file ID.
  thumbnailFileName
    string    Thumbnail file name.
  thumbnailFileSize
    integer    Thumbnail file size, in bytes.
  pdfFileId
    string    PDF file ID.
  pdfFileName
    string    PDF file name.
  pdfFileSize
    integer    PDF file size, in bytes.
  fileUrl
    string    File URL.
  thumbnailUrl
    string    Thumbnail file URL.
  pdfUrl
    string    PDF file URL.
  creationTimestamp
    integer    Timestamp when the file was created.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
