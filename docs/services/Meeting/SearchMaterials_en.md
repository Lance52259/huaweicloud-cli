# SearchMaterials

This API is used to query bulletin board materials in pages.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/materials`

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
    optional    string    query    Search criteria. Fuzzy search by material name and updater is supported.
```

## Examples

1. Run `hcloud Meeting SearchMaterials --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchMaterials --skeleton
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
hcloud Meeting SearchMaterials --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].id
    string    Material ID.
  data.[N].lastUpdatedBy
    string    Updater.
  data.[N].updateTime
    integer    Update time.
  data.[N].materialName
    string    Material name.
  data.[N].materialResolution
    string    Material resolution.
  data.[N].materialSizeStr
    string    Material size (including the unit).
  data.[N].filePath
    string    URL for downloading the material from Clouddrive.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "data": {
    "filePath": "https://mock/download-file",
    "id": "835fe0052b2b4cc0ae1704fddad9e683",
    "lastUpdatedBy": "",
    "materialName": "test",
    "materialResolution": "",
    "materialSizeStr": "462.71KB",
    "updateTime": "1551755880176"
  },
  "limit": 5,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
