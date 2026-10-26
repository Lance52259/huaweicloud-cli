# SearchPrograms

This API is used to query bulletin board programs.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/programs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    optional    string    query    Search criteria. Fuzzy search by program name and updater is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchPrograms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchPrograms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchPrograms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  data.[N].id
    string    Program ID.
  data.[N].lastUpdatedBy
    string    Updater.
  data.[N].updateTime
    integer    Update time.
  data.[N].programName
    string    Program name.
  data.[N].materialSizeStr
    string    Total size of program materials (including the unit).
  data.[N].playTime
    integer    Total playback duration of a program, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": {
    "id": "e36e633ccaee4cd0a6ffda6b6a65473c",
    "lastUpdatedBy": "",
    "materialSizeStr": "462.71KB",
    "playTime": 10,
    "programName": "VCpBgDe4IM",
    "updateTime": 1593538222443
  },
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
