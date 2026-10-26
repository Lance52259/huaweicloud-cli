# SearchPublications

This API is used to query bulletin board publications.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/publications`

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
    optional    string    query    Search criteria. Fuzzy search by name is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchPublications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchPublications --skeleton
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
hcloud Meeting SearchPublications --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Publication ID.
  data.[N].lastUpdatedBy
    string    Updater.
  data.[N].createTime
    integer    Creation time.
  data.[N].updateTime
    integer    Update time.
  data.[N].publishName
    string    Publication name.
  data.[N].publishScope
    string    Publication scope.
  data.[N].startTime
    integer    Start time.
  data.[N].endTime
    integer    End time.
  data.[N].publishStatus
    string    Publication status on the current time.
    * NOT_ONLINE: to be published.
    * PUBLISHING: being published.
    * ALREADY_OFFLINE: removed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "createTime": 1593538236711,
      "endTime": 253402271999000,
      "id": "2baafa7ffef04c62a3c3f79f9f8a1a3a",
      "lastUpdatedBy": "",
      "publishName": "cCu78RV8Ai",
      "publishScope": "",
      "publishStatus": "PUBLISHING",
      "startTime": 0,
      "updateTime": 1593538236711
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
