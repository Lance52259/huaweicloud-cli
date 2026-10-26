# ListProductJoinSystem

Query basic information of interconnection systems. This API is only used for NFVO scenario.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/ies/systemaccessservice/v1/openapi/instance`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListProductJoinSystem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
