# ShowSpResource

This API is used by an SP administrator to query all resources of the SP, including used resources.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/sp/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --queryGroup
    optional    boolean    query    Whether to return media ingestion group IDs during resource information query. By default, media ingestion group IDs are not returned.
```

## Examples

```bash
hcloud Meeting ShowSpResource --cli-profile=profileName --X-Access-Token=value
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
  corpCount.sumCount
    integer    Total number of resources.
  corpCount.trialCount
    integer    Number of rewarded resources.
  corpCount.expiredCount
    integer    Number of expired resources.
  corpCount.expiringCount
    integer    Number of resources that are about to expire in 30 days.
  corpCount.usedCount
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
  enablePstn
    boolean    Whether PSTN is enabled during enterprise creation.
  enableSMS
    boolean    Whether to send meeting notifications by SMS message.
  groupList.[N].groupId
    string    Media ingestion group ID.
  groupList.[N].groupName
    string    Group name.
  groupList.[N].groupType
    integer    Group type.
  groupList.[N].remarks
    string    Group remarks.
  groupList.[N].regionId
    string    Region ID. This parameter is mandatory only in the service list grouping scenario.
  groupList.[N].status
    integer    Group status.
    - 0: normal.
    - 1: disabled. After service list grouping is disabled, new enterprises will not be automatically allocated to this group.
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
  "corpCount": {
    "expiredCount": 0,
    "expiringCount": 0,
    "sumCount": 1,
    "trialCount": 0,
    "usedCount": 0
  },
  "enablePstn": true,
  "enableSMS": true,
  "groupList": [
    {
      "groupId": "297e87ec7713734b01771458c2d80000",
      "groupName": "Test group",
      "groupType": 3,
      "regionId": "393e8fec7413734b01s71458c2d80s01",
      "remarks": "Test",
      "status": 0
    }
  ],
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
