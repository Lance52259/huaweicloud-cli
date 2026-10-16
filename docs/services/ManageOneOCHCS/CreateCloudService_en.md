# CreateCloudService

Creating Cloud Service Deployment Information.

**Interface SLA:**
Note: If the total number of created cloud service deployment information instances exceeds 100, the query fails if the API for querying cloud service deployment information is frequently called.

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
- Request: `POST /rest/cmdb/v2/cloud-services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --indexName
    required    string    body    Indicates the cloud service index.
  --version
    required    string    body    Indicates the cloud service version.
  --associatedCloudServiceIds.[N]
    optional    array<string>    body    Indicates the ID list of associated cloud service deployment information.
  --extendInfos.[N].key
    optional    string    body    Indicates the key.
  --extendInfos.[N].remark
    optional    string    body    Indicates the remark.
  --extendInfos.[N].value
    optional    string    body    Indicates the value.
  --isLocal
    optional    boolean    body    Whether is Local
  --name
    optional    string    body    Indicates the cloud service name.
  --nodeIds.[N]
    optional    array<string>    body    Indicates the deployment node ID list.
  --nodeNames.[N]
    optional    array<string>    body    Indicates the deployment node name list.
  --regionCode
    optional    string    body    Indicates the region Code.
  --regionId
    optional    string    body    Indicates the region ID.
  --systemLanguage
    optional    string    body    Indicates the user system language.
  --timezone
    optional    string    body    Indicates the cloud service time zone.
```

## Examples

1. Run `hcloud ManageOneOCHCS CreateCloudService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateCloudService --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "extendInfos": [
      {
        "key": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "indexName": "value",
    "isLocal": true,
    "name": "value",
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
    "regionCode": "value",
    "regionId": "value",
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "C726DF8E2E8446FDA17D6D3B7C495DFF"
}
```

## Common Error Codes

No built-in error code data for this service.
