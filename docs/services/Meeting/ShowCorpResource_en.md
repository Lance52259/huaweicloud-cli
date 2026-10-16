# ShowCorpResource

This API is used by an enterprise administrator to query details of enterprise resources and service permissions, including used resource details.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/corp/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowCorpResource --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  te1080pHardCount.sumCount
    integer    Total number of resources.
  te1080pHardCount.trialCount
    integer    Number of rewarded resources.
  te1080pHardCount.expiredCount
    integer    Number of expired resources.
  te1080pHardCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  te1080pHardCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  te720pHardCount.sumCount
    integer    Total number of resources.
  te720pHardCount.trialCount
    integer    Number of rewarded resources.
  te720pHardCount.expiredCount
    integer    Number of expired resources.
  te720pHardCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  te720pHardCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  teSoftCount.sumCount
    integer    Total number of resources.
  teSoftCount.trialCount
    integer    Number of rewarded resources.
  teSoftCount.expiredCount
    integer    Number of expired resources.
  teSoftCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  teSoftCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  roomCount.sumCount
    integer    Total number of resources.
  roomCount.trialCount
    integer    Number of rewarded resources.
  roomCount.expiredCount
    integer    Number of expired resources.
  roomCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  roomCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  recordCapability.sumCount
    integer    Total number of resources.
  recordCapability.trialCount
    integer    Number of rewarded resources.
  recordCapability.expiredCount
    integer    Number of expired resources.
  recordCapability.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  recordCapability.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  confCallCount.sumCount
    integer    Total number of resources.
  confCallCount.trialCount
    integer    Number of rewarded resources.
  confCallCount.expiredCount
    integer    Number of expired resources.
  confCallCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  confCallCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  liveCount.sumCount
    integer    Total number of resources.
  liveCount.trialCount
    integer    Number of rewarded resources.
  liveCount.expiredCount
    integer    Number of expired resources.
  liveCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  liveCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  thirdPartyHardCount.sumCount
    integer    Total number of resources.
  thirdPartyHardCount.trialCount
    integer    Number of rewarded resources.
  thirdPartyHardCount.expiredCount
    integer    Number of expired resources.
  thirdPartyHardCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  thirdPartyHardCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  hwVisionCount.sumCount
    integer    Total number of resources.
  hwVisionCount.trialCount
    integer    Number of rewarded resources.
  hwVisionCount.expiredCount
    integer    Number of expired resources.
  hwVisionCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  hwVisionCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  ideaHubCount.sumCount
    integer    Total number of resources.
  ideaHubCount.trialCount
    integer    Number of rewarded resources.
  ideaHubCount.expiredCount
    integer    Number of expired resources.
  ideaHubCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  ideaHubCount.usedCount
    integer    Number of used resources, expect for recording storage space, number of concurrent participants, and number of live broadcast ports.
  vmr.[N].vmrPkgId
    string    ID of the cloud meeting room package.
  vmr.[N].vmrName
    string    Name of a cloud meeting room package.
  vmr.[N].vmrPkgParties
    integer    Number of concurrent participants in the cloud meeting room package.
  vmr.[N].vmrPkgCount
    integer    Number of cloud meeting room packages of this specification.
  vmr.[N].vmrPkgUsedCount
    integer    Number of allocated cloud meeting room packages of this specification.
  enablePstn
    boolean    Whether PSTN is enabled when the enterprise was created.
  enableSMS
    boolean    Whether to send meeting notifications by SMS message.
  enableHybridCloud
    boolean    Whether the hybrid cloud mode is enabled.
  enableCloudDisk
    boolean    Whether Clouddrive is enabled.
  enableUc
    boolean    Whether to enable UC functions.
  enableAiMinutes
    boolean    Whether automatic generation of meeting minutes is enabled.
  singleConfCallCount
    integer    Number of concurrent participants in a single meeting.
  confLength
    integer    Meeting duration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "confCallCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 6
  },
  "confLength": 0,
  "enableAiMinutes": false,
  "enableCloudDisk": true,
  "enableHybridCloud": true,
  "enablePstn": true,
  "enableSMS": true,
  "enableUc": true,
  "hwVisionCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 2,
    "trialCount": 0,
    "usedCount": 0
  },
  "ideaHubCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 0,
    "trialCount": 0,
    "usedCount": 0
  },
  "liveCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 6
  },
  "recordCapability": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 5
  },
  "roomCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 4
  },
  "singleConfCallCount": 0,
  "te1080pHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 1
  },
  "te720pHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 2
  },
  "teSoftCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 3
  },
  "thirdPartyHardCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 20,
    "trialCount": 0,
    "usedCount": 7
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
  "error_msg": "Invalid parameters.",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
