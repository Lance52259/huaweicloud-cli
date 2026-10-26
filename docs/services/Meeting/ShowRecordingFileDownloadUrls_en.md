# ShowRecordingFileDownloadUrls

This API is used to query the download links of a meeting's recording files.
> * Only enterprise administrators can query download links of recording files.
> * This API is available only for some enterprises. Contact Huawei sales personnel and provide your enterprise ID to apply for this API.


- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/record/downloadurls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --X-Authorization-Type
    optional    string    header    ‘Whether the request is sent from a third-party portal.’
  --X-Site-Id
    optional    string    header    ID of the HCS Online site where the authentication is performed.
  --confUUID
    required    string    query    UUID of a meeting, which can be obtained by following the instructions provided in [[Querying the Recording File List](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0048.html)].
  --limit
    optional    integer    query    Number of records to return. The maximum value is 500.
  --offset
    optional    integer    query    Offset of the number of records.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ShowRecordingFileDownloadUrls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ShowRecordingFileDownloadUrls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "confUUID": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ShowRecordingFileDownloadUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  recordUrls.[N].confUuid
    string    Meeting UUID.
  recordUrls.[N].urls.[N].token
    string    Token used for authentication during download. (A token is valid within one hour and expires immediately after being used.)
  recordUrls.[N].urls.[N].fileType
    string    File type.
    * Aux: presentation (720p video of shared screens in the meeting)
    * Hd: high definition (1080p or 720 participant video in the meeting. The resolution is the same as that of the video during the meeting.)
    * Sd: standard definition (combination of the participant video and presentation in the meeting. The participant video is displayed in a large screen, and the presentation is displayed in a small screen in the lower right corner. The resolution is 4CIF.)
  recordUrls.[N].urls.[N].url
    string    File download URL, which contains a maximum of 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "recordUrls": [
    {
      "confUuid": "7206baf3595411eab96df9726995e579",
      "urls": [
        {
          "fileType": "Aux",
          "token": "177e1ba1230ad98b15b4df21d72ffa51",
          "url": "https://{vod_endpoint}/download/typeThree/video/resource/00037/00037ed2-351a-4741-8ce6-a2078f21ba6b/videoAux/0_0.mp4"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
