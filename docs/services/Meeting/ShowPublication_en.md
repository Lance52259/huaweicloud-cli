# ShowPublication

This API is used to query details of a publication by ID.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/sss/publications/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Publication ID.
```

## Examples

```bash
hcloud Meeting ShowPublication --cli-profile=profileName --X-Access-Token=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Publication ID.
  lastUpdatedBy
    string    Updater.
  createTime
    integer    Creation time.
  updateTime
    integer    Update time.
  publishName
    string    Publication name.
  publishScope
    string    Publication scope.
  startTime
    integer    Start time.
  endTime
    integer    End time.
  publishStatus
    string    Publication status on the current time.
    * NOT_ONLINE: to be published.
    * PUBLISHING: being published.
    * ALREADY_OFFLINE: removed.
  programList.[N].id
    string    Program ID.
  programList.[N].lastUpdatedBy
    string    Updater.
  programList.[N].updateTime
    integer    Update time.
  programList.[N].programName
    string    Program name.
  programList.[N].materialSizeStr
    string    Total size of program materials (including the unit).
  programList.[N].playTime
    integer    Total playback duration of a program, in seconds.
  deptList.[N].deptCode
    string    Department code.
  deptList.[N].deptName
    string    Department name.
  deviceList.[N].deviceUserId
    string    Device user ID.
  deviceList.[N].deviceName
    string    Device name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createTime": 1593538210692,
  "deptList": [
    {
      "deptCode": "SZ1mBIAdBP",
      "deptName": null
    }
  ],
  "deviceList": [
    {
      "deviceName": null,
      "deviceUserId": "B6l75EEqjh"
    }
  ],
  "endTime": 253402271999000,
  "id": "bfccb099e6e34dca95f72c1404c68cd9",
  "lastUpdatedBy": "",
  "programList": [
    {
      "id": "f7350ac9a4aa41beac142dd588f39fbe",
      "lastUpdatedBy": "",
      "materialSizeStr": "462.71KB",
      "playTime": 10,
      "programName": "c5bc3AwzNr",
      "updateTime": 1593538210605
    }
  ],
  "publishName": "NZmsGuY4J6",
  "publishScope": "",
  "publishStatus": "PUBLISHING",
  "startTime": 0,
  "updateTime": 1593538210692
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
