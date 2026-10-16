# ShowControlItemInfos

Querying the Control Item List

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/unifiedlicense/v1/controlitems`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --condition
    optional    string    query    Indicates the query condition.#/definitions/ControlItemRequestCondition
  --pageNo
    optional    integer    query    Page number.
  --pageSize
    optional    integer    query    Size of each page.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowControlItemInfos --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "controlItemInfos": [
      {
        "azId": "",
        "azName": "",
        "belongSoftware": "ENGINE",
        "belongType": "1",
        "excessesAlarmId": "",
        "excessesTime": 0,
        "expiryTime": 1767139200000,
        "gracePeriodRemainingDays": 82,
        "gracePeriodTime": 1772323200000,
        "isSendThresholdAlarm": true,
        "itemCode": "test_code_001",
        "itemDetails": [],
        "itemName": "test_code_001_name",
        "itemType": 1,
        "licenseExpiryRemainingDays": 22,
        "preExcessesAlarmId": "",
        "preExcessesThreshold": 90,
        "regionId": "test_regionId",
        "regionName": "test_regionName",
        "remainDay": 22,
        "serviceExpiryRemainingDays": -1,
        "serviceExpiryTime": 0,
        "startTime": 0,
        "systemId": "test_systemId",
        "total": 1,
        "used": 1,
        "usedDetailList": [],
        "usedDetailStr": "",
        "usedLink": ""
      }
    ],
    "regionNames": [
      "test_regionName"
    ],
    "totalNums": 1
  },
  "message": "success",
  "retCode": "00000000",
  "retDesc": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
