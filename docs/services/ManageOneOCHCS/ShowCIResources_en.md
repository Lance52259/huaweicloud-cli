# ShowCIResources

Query tenant resources in pages. Incremental queries are supported.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/tenant/resources/{{class-name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --class-name
    required    string    path    Indicates the name of a resource class. The value is selected from resource types and view types provided in  *Resources* *Northbound* *Model*.
  --condition
    optional    string    query    Indicates the condition for incremental queries. Format example: last_Modified+%3e%3d+timeStamp1+%26+last_Modified+%3c+timeStamp2, which is encoded from last_Modified ≥ timeStamp1 & last_Modified < timeStamp2. 
    In the format example: 
    * **last_Modified** indicates the resource change time and is used to enable incremental queries.
    * **timeStamp1** and **timeStamp2** are the values of **last_Modified** in ms.
  --limit
    optional    integer    query    Indicates the maximum number of resources that can be queried. The default value **100** is used if you do not set it.
  --offset
    optional    integer    query    Offset. The value of this parameter must be a multiple of the limit value.
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowCIResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCIResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "class-name": "value"
  },
  "query": {
    "condition": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ShowCIResources --cli-profile=profileName --cli-jsonInput=request.json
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
      "fixedIpAddress": "127.0.0.1",
      "floatingIpAddress": "127.0.0.1",
      "id": 3182629408092289,
      "last_Modified": 1478927053253,
      "nativeId": "floatingip_419",
      "networkId": 1498198737218387000,
      "ownerId": 5318291468231165000,
      "portId": 8649569718647558,
      "projectId": "tenant_300_84",
      "regionId": 1,
      "regionName": "Global",
      "resId": 5124422638412484000,
      "routerId": 8894869722586954000,
      "status": "ACTIVE",
      "unuseTime": "",
      "useTime": "2016-11-12T10:30:13"
    }
  ],
  "pageSize": 1,
  "totalNum": 88,
  "totalPageNo": 88
}
```

## Common Error Codes

No built-in error code data for this service.
