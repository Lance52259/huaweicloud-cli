# UpdatePublication

This API is used to modify a bulletin board publication.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/sss/publications/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Publication ID.
  --deptList.[N]
    required    array<string>    body    List of codes of departments that a publication is published to.
  --deviceList.[N]
    required    array<string>    body    List of IDs of devices that the publication is published to.
  --endTime
    required    integer    body    End time.
  --publishName
    required    string    body    Publication name.
  --startTime
    required    integer    body    Start time.
  --programList.[N]
    optional    array<string>    body    List of published program IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdatePublication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdatePublication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "deptList": [
      {}
    ],
    "deviceList": [
      {}
    ],
    "endTime": 253402271999000,
    "programList": [
      {}
    ],
    "publishName": "u0XXszQ9MV",
    "startTime": 0
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdatePublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
