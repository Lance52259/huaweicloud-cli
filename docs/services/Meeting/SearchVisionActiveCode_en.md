# SearchVisionActiveCode

This API is used by an enterprise administrator to query activation codes by page. Fuzzy query by activation code or terminal name is supported.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/vision/activecode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --devType
    optional    string    query    Terminal type.
    * idea-hub: IdeaHub.
    * huawei-vision: smart TV.
    * welink-desktop(iwb): whiteboard.
    * smart-rooms: SmartRooms.
  --limit
    optional    integer    query    Number of records to be queried.
    Default value: 10.
  --offset
    optional    integer    query    Query offset. If the value exceeds the maximum number of records available, records on the last page are returned.
    Default value: 0.
  --searchKey
    optional    string    query    Search criteria. Fuzzy search by activation code or terminal name is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchVisionActiveCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchVisionActiveCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "devType": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Unique ID of the activation code.
  data.[N].activeCode
    string    Activation code.
  data.[N].devName
    string    Terminal name.
  data.[N].devType
    string    Terminal type.
  data.[N].deptCode
    string    Department code.
  data.[N].deptName
    string    Department name.
  data.[N].expireDate
    integer    Expiration timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": [
    {
      "activeCode": "324****97",
      "deptCode": "1",
      "deptName": "test department",
      "devName": "test_device",
      "devType": "idea-hub",
      "expireDate": 1611250137942,
      "id": "6d35397d67504dd1b7e1766a25f1be12"
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
