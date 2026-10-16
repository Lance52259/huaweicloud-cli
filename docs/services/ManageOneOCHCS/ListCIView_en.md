# ListCIView

Query CI view classes in pages.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|30 times/minute|
|TP50 request latency|2000 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/views`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pageNo
    optional    integer    query    Indicates the number of a page. For example, **1** indicates the first page.
  --pageSize
    optional    integer    query    Indicates the number of CI view classes on each page, which works together with **pageNo**.
```

## Examples

```bash
hcloud ManageOneOCHCS ListCIView --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currentPage": 1,
  "objList": [
    {
      "attribute": [
        {
          "alias": "last_Modified",
          "attrName": "LAST_MODIFIED",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "useTime",
          "attrName": "USETIME",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "unuseTime",
          "attrName": "UNUSETIME",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "fixedIpAddress",
          "attrName": "FIXEDIPADDRESS",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "floatingIpAddress",
          "attrName": "FLOATINGIPADDRESS",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "projectId",
          "attrName": "PROJECTID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "resId",
          "attrName": "RESID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "nativeId",
          "attrName": "NATIVEID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "ownerId",
          "attrName": "OWNERID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "regionId",
          "attrName": "REGIONID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "floatingIpsId",
          "attrName": "FLOATINGIPSID",
          "containerAlias": "IPSEVENT"
        },
        {
          "alias": "regionName",
          "attrName": "REGIONNAME",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "status",
          "attrName": "STATUS",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "routerId",
          "attrName": "ROUTERID",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "portId",
          "attrName": "PORTID",
          "containerAlias": "FLOATING"
        },
        {
          "alias": "networkId",
          "attrName": "NETWORKID",
          "containerAlias": "FLOATING"
        }
      ],
      "description": "1.0",
      "name": "CLOUD_FLOATING_IPS_VIEW",
      "source": []
    }
  ],
  "pageSize": 1,
  "totalNum": 2,
  "totalPageNo": 2
}
```

## Common Error Codes

No built-in error code data for this service.
