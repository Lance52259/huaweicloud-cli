# ListHourPackagesType

Queries hourly package types that can be subscribed to.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/products/hour-packages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_resource_spec_code
    optional    string    query    Resource specification code of the pay-per-use desktop of the hourly package.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 1000 and defaults to **1000**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --resource_spec_code
    optional    string    query    Resource specification code of the hourly package.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListHourPackagesType --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListHourPackagesType --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_resource_spec_code": "value",
    "limit": 1,
    "offset": 1,
    "resource_spec_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListHourPackagesType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  hour_packages.[N].cloud_service_type
    string    Code of the cloud service type to which the resource belongs.
  hour_packages.[N].resource_type
    string    Resource type.
  hour_packages.[N].resource_spec_code
    string    Resource specification code of the hourly package.
  hour_packages.[N].desktop_resource_spec_code
    string    Resource specification code of the pay-per-use desktop of the hourly package.
  hour_packages.[N].descriptions.zh_cn
    string    Description in Chinese.
  hour_packages.[N].descriptions.en_us
    string    Description in English.
  hour_packages.[N].package_duration
    integer    Available duration of the package, in hour.
  hour_packages.[N].domain_ids.[N]
    array<string>    ID of the dedicated domain (**domainId**) supported by the product package.
  hour_packages.[N].status
    string    Product status. The options are **normal**, **sellout**, and **abandon**.
  total_count
    integer    Total number of AZs where Huawei Cloud Workspace is available.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hour_packages": [
    {
      "cloud_service_type": "string",
      "descriptions": {
        "en_us": "string",
        "zh_cn": "string"
      },
      "desktop_resource_spec_code": "string",
      "domain_ids": [
        "string"
      ],
      "package_duration": 0,
      "resource_spec_code": "string",
      "resource_type": "string",
      "status": "normal"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
