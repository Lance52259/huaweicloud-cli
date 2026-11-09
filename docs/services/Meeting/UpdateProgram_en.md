# UpdateProgram

This API is used to update a bulletin board program.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/sss/programs/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Publication ID.
  --programName
    required    string    body    Program name.
  --programItemList.[N].materialId
    optional    string    body    Material ID.
  --programItemList.[N].playTime
    optional    integer    body    Playback duration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateProgram --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateProgram --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "programItemList": [
      {
        "materialId": "dcf8988212414ecba07368ed1d5f8916",
        "playTime": 10
      }
    ],
    "programName": "kY234TVnlL"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateProgram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
