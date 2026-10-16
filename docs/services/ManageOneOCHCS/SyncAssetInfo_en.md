# SyncAssetInfo

This API is used to synchronize system version information.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdb/v2/system-version-infos/synchronize`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pageNo
    optional    integer    query    Indicates the page number. The default value is 1.
  --pageSize
    optional    integer    query    Indicates the page size. The default value is 20 and the maximum value is 1000.
```

## Examples

```bash
hcloud ManageOneOCHCS SyncAssetInfo --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_list": [
    {
      "assetAddr": "192.168.0.0",
      "assetIdent": "09660fde-10e8-4505-8433-d823c7ab6f0d",
      "assetName": "linux-host1",
      "productName": "vUGW",
      "productPatchVersion": [
        "V100R018C00SPC101"
      ],
      "productVersion": "V100R018C00",
      "sub_product_list": [
        {
          "productName": " PlatForm1",
          "productPatchVersion": [
            "V100R017C10SPC101",
            "V100R017C10SPC101"
          ],
          "productVersion": "V100R017C10"
        }
      ]
    },
    {
      "assetAddr": "192.168.0.0",
      "assetIdent": "09660fde-11e8-4505-8433-d823c7ab6f0d",
      "assetName": "linux-host2",
      "productName": "vUSN",
      "productPatchVersion": [
        "V100R018C00SPC101"
      ],
      "productVersion": "V100R018C00"
    }
  ],
  "result_code": "200",
  "totalNum": "2"
}
```

## Common Error Codes

No built-in error code data for this service.
