# ShowProductInfos

Querying product information

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/unifiedlicense/v1/products`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --condition
    optional    string    query    Indicates the query condition.#/definitions/RequestLicenseQueryProductCondition
  --pageNo
    optional    integer    query    Page number.
  --pageSize
    optional    integer    query    Size of each page.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowProductInfos --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Data/Abnormal Details
  data.products
    array    Queried product information.
  data.products.azId
    string    AZ ID
  data.products.azName
    string    az name
  data.products.connectAbnormalReason
    string    Connection exception cause
  data.products.connectStatus
    integer    Connection status. The options are as follows: 1: not displayed; 0: abnormal; 1: normal.
  data.products.currentSystemMode
    integer    Modes supported by the system: 1. Product; 2. Cloud service; 3. Product & cloud service
  data.products.esn
    string    System ESN
  data.products.gracePeriodRemainingDays
    integer    Grace Remaining Days
  data.products.gracePeriodTime
    integer    Grace Date
  data.products.isSupportRevoke
    boolean    The product license is mandatory. Whether to support invalidation files.
  data.products.lastConnectCostTime
    integer    Time spent on the last connection
  data.products.lastConnectTime
    integer    Last Connection Timestamp
  data.products.licenseExpiryRemainingDays
    integer    Remaining license expiration days
  data.products.licenseExpiryTime
    integer    License Expiration Time
  data.products.productCode
    string    Product Code
  data.products.regionId
    string    Region ID
  data.products.regionName
    string    Region Name
  data.products.serviceExpiryRemainingDays
    integer    Remaining Days of Warranty Expiration
  data.products.serviceExpiryTime
    integer    Maintenance Expiration Time
  data.products.systemId
    string    System ID
  data.products.systemName
    string    System name/Product name, internationalization key
  data.products.systemSupportMode
    integer    Modes supported by the system: 1. Product; 2. Cloud service; 3. Product & cloud service
  data.products.trialExpiryTime
    integer    Expiration time of the trial license
  data.regionNames
    array    Indicates the names of all queried regions.
  data.totalNums
    integer    Number of queried product information records.
  message
    string    Internationalization information
  retCode
    string    Service result code.
  retDesc
    string    Business results
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "products": [
      {
        "azId": "string",
        "azName": "string",
        "connectAbnormalReason": "string",
        "connectStatus": 0,
        "currentSystemMode": 0,
        "esn": "string",
        "gracePeriodRemainingDays": 0,
        "gracePeriodTime": 0,
        "isSupportRevoke": true,
        "lastConnectCostTime": 0,
        "lastConnectTime": 0,
        "licenseExpiryRemainingDays": 0,
        "licenseExpiryTime": 0,
        "productCode": "string",
        "regionId": "string",
        "regionName": "string",
        "serviceExpiryRemainingDays": 0,
        "serviceExpiryTime": 0,
        "systemId": "string",
        "systemName": "string",
        "systemSupportMode": 0,
        "trialExpiryTime": 0
      }
    ],
    "regionNames": [
      "string"
    ],
    "totalNums": 0
  },
  "message": "string",
  "retCode": "string",
  "retDesc": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "retCode": "00000003",
  "retDesc": "internal error"
}
```

## Common Error Codes

No built-in error code data for this service.
