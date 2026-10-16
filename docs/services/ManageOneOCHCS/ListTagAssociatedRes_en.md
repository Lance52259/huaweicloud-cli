# ListTagAssociatedRes

Query tags associated resource.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/resources/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --pageNo
    required    integer    query    Indicates the page no.
  --pageSize
    required    integer    query    Indicates the page size.
  --tagId
    required    string    query    Indicates the tag id.
  --logicalRegionIds
    optional    string    query    Indicates the logical region id.
  --resourceType
    optional    string    query    Indicates the resource type.Tenant resources are all lowercase letters. The following system resources are all lowercase letters,SYS_PhysicalHost, SYS_VM, SYS_BusinessRegion, SYS_ResourcePool, SYS_Azone, SYS_Cluster, SYS_Volume, SYS_Flavor, and SYS_Image.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "logicalRegionIds": "value",
    "pageNo": 1,
    "pageSize": 1,
    "resourceType": "value",
    "tagId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "mouiUrl": "/mouiwebsite/moui.html?resType=SYS_HighdensityServer\u0026resId=7222EA805A7F39968F7AC84EB20D9EEE",
      "name": "XXX",
      "resId": "7222EA805A7F39968F7AC84EB20D9EEE",
      "resType": "SYS_HighdensityServer"
    }
  ],
  "errorMsg": null,
  "pageNo": 1,
  "pageSize": 10,
  "resourceTypes": {
    "current": "SYS_HighdensityServer",
    "datas": [
      {
        "i18n": {
          "en_US": {
            "id": "ID",
            "name": "Name"
          },
          "resourceType_en_US": "High-Density Server",
          "resourceType_zh_CN": "XXX",
          "zh_CN": {
            "id": "ID",
            "name": "mingcheng"
          }
        },
        "isSupportJump": true,
        "resourceType": "SYS_HighdensityServer"
      }
    ]
  },
  "retCode": "00000000",
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
