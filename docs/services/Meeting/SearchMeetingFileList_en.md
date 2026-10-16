# SearchMeetingFileList

This API is used by a user to query meeting minutes of the user.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/meeting-files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
  --searchKey
    optional    string    query    Search criteria.
```

## Examples

1. Run `hcloud Meeting SearchMeetingFileList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchMeetingFileList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchMeetingFileList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  offset
    integer    Number of the query start page. The value starts from 0.
  limit
    integer    Number of records displayed per page.
    Default value: 10.
  count
    integer    Total number of records.
  data.[N]
    array<string>    List of meeting minutes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": {
    "creationTimestamp": 1592795500847,
    "fileCode": "31531e3de7904613a2364c9e1df1fe11",
    "fileId": "5",
    "fileName": "20200622_111136_meeting_record.White.cwb",
    "fileSize": 8044,
    "pdfFileId": "7",
    "pdfFileName": "20200622_111136_meeting_record.White.pdf",
    "pdfFileSize": 63787,
    "thumbnailFileId": "6",
    "thumbnailFileName": "20200622_111136_meeting_record.White.jpg",
    "thumbnailFileSize": 62816,
    "topic": "20200622_111136_meeting_record.White",
    "userId": "562ed8350ad5472a807ba41c22e77ae6"
  },
  "limit": 10,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
