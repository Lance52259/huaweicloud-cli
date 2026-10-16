# ShowCloudServiceInfos

Querying Cloud Service Information

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/unifiedlicense/v1/cloudservices`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --condition
    optional    string    query    Indicates the query condition.#/definitions/RequestLicenseQueryCloudServiceCondition
  --pageNo
    optional    integer    query    Page number.
  --pageSize
    optional    integer    query    Size of each page.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCloudServiceInfos --cli-profile=profileName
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
    "cloudServices": [
      {
        "azId": "",
        "azName": "",
        "connectAbnormalReason": null,
        "connectStatus": -1,
        "currentSystemMode": 2,
        "lastConnectCostTime": 0,
        "lastConnectTime": 0,
        "offeringServiceName": "hws.service.type.xxxx",
        "regionId": "region_id",
        "regionName": "region_name",
        "systemId": "test_system_id",
        "systemName": "system_name",
        "systemSupportMode": 3,
        "trialExpiryTime": 1768226446864
      }
    ],
    "regionNames": [
      "region_name"
    ],
    "totalNums": 59
  },
  "message": "success",
  "retCode": "00000000",
  "retDesc": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
