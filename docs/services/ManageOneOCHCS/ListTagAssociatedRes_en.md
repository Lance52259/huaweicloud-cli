# ListTagAssociatedRes

Query tags associated resource.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/resources/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
