# ListResourceSpecs

This API is used to query resource specifications of a cloud service type on the customer self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/products/resource-specs-query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language.zh_CN: Chinese.en_US: English.Default value: zh_CN
  --charge_mode
    required    string    body    Billing mode. 1: yearly/monthly 3: pay-per-use
  --cloud_service_type
    required    string    body    Cloud service type code.
  --region_code
    required    string    body    Cloud service region code.
  --resource_type
    required    string    body    Resource type code.
  --filters.[N].key
    optional    string    body    Key of a filter condition. RESOURCE_SPEC: resource specification code or name.
  --filters.[N].value
    optional    string    body    Value of the filter condition. Fuzzy search is supported. Only prefix matching, suffix matching, and contains (infix) matching are supported.
  --limit
    optional    integer    body    Number of records displayed per page.
  --marker
    optional    string    body    Pagination information, which is obtained from the pagination query information returned in the last API call.
```

## Examples

1. Run `hcloud BSSINTL ListResourceSpecs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListResourceSpecs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "charge_mode": "value",
    "cloud_service_type": "value",
    "filters": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "limit": 1,
    "marker": "value",
    "region_code": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud BSSINTL ListResourceSpecs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    Backward pagination identifier. This serves as the starting marker for the next page of data. If a value is present, it indicates that a subsequent page exists; if null, it indicates that there is no further data available.
  cloud_service_basics.[N].cloud_service_type
    string    Cloud service type code.
  cloud_service_basics.[N].cloud_service_type_name
    string    Cloud service type name.
  cloud_service_basics.[N].resource_type
    string    Resource type code.
  cloud_service_basics.[N].resource_type_name
    string    Resource type name.
  cloud_service_basics.[N].resource_spec
    string    Resource specification code of the cloud service type.
  cloud_service_basics.[N].resource_spec_name
    string    Resource specification name of the cloud service type.
  cloud_service_basics.[N].charge_mode
    string    Billing mode. 1: yearly/monthly 3: pay-per-use
  cloud_service_basics.[N].region_code
    string    Cloud service region code
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_service_basics": [
    {
      "charge_mode": 3,
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "Elastic Cloud Server",
      "region_code": "ap-southeast-1",
      "resource_spec": "ac3.2xlarge.2.linux",
      "resource_spec_name": "ARM Enhaced General Computing|ac3.2xlarge.2|8vCPUs|14.5GB|linux",
      "resource_type": "hws.resource.type.vm",
      "resource_type_name": "Cloud Host"
    }
  ],
  "page_info": {
    "next_marker": "ac3.2xlarge.2.linux"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
