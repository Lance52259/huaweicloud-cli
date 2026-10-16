# ShowProgram

This API is used to query program details by ID.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/programs/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Program ID.
```

## Examples

```bash
hcloud Meeting ShowProgram --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Program ID.
  lastUpdatedBy
    string    Updater.
  updateTime
    integer    Update time.
  programName
    string    Program name.
  materialSizeStr
    string    Total size of program materials (including the unit).
  playTime
    integer    Total playback duration of a program, in seconds.
  programItemList.[N].materialId
    string    Material ID.
  programItemList.[N].materialName
    string    Material name.
  programItemList.[N].filePath
    string    Path for downloading a material from Clouddrive.
  programItemList.[N].playTime
    integer    Playback duration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "0b95f012274443a1bb0a223c131284a6",
  "lastUpdatedBy": "",
  "materialSizeStr": "462.71KB",
  "playTime": 10,
  "programItemList": [
    {
      "filePath": "https://mock/download-file",
      "materialId": "c704066824c74dd79afc2e66f433b186",
      "materialName": "20200616165610218test_upload_material",
      "playTime": 10
    }
  ],
  "programName": "LhL85eKrB9",
  "updateTime": 1593538299852
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
