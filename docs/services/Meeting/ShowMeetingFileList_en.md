# ShowMeetingFileList

This API is used to open the list of meeting minutes of a user after the user scans the QR code using the Huawei Cloud Meeting app. QR code content: cloudlink://cloudlink.huawei.com/h5page?action=OPEN_MEETING_FILE_LIST&key1=value1&key2=value2. The number of keys and values may change. After parsing the request, the client saves all keys and values as a map and uses them as input parameters when initiating subsequent requests.


- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/sss/meeting-files/open-meeting-file-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --{*}
    optional    string    body    -
```

## Examples

```bash
hcloud Meeting ShowMeetingFileList --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
