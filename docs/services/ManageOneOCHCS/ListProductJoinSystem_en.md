# ListProductJoinSystem

Query basic information of interconnection systems. This API is only used for NFVO scenario.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/ies/systemaccessservice/v1/openapi/instance`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --product
    required    string    query    Indicates the product name.
  --hostname
    optional    string    query    Indicates the system IP address.
  --isGetPage
    optional    string    query    Specify whether to get page.
  --name
    optional    string    query    Indicates the system name.
  --pageNo
    optional    integer    query    Indicates the page number.
  --pageSize
    optional    integer    query    Indicates the page size.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListProductJoinSystem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "hostname": "value",
    "isGetPage": "value",
    "name": "value",
    "pageNo": 1,
    "pageSize": 1,
    "product": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "createTime": "2016-12-01 03:04:55",
    "hostName": "*.*.*.*",
    "lastModifyTime": "2016-12-01 03:03:50",
    "name": "zhangsan",
    "nativeId": "*.*.*.*",
    "product": "controller",
    "productName": "ACCampus",
    "protocol": "REST",
    "regionId": "1",
    "systemId": "7780997496678239816",
    "vendor": "HUAWEI",
    "version": "V300R001C10"
  }
]
```

## Common Error Codes

No built-in error code data for this service.
