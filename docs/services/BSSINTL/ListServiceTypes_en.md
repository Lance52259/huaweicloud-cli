# ListServiceTypes

This API is used to query cloud service types on the partner sales platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/products/service-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language.zh_CN: Chinese.en_US: English.Default value: zh_CN
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0. NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned.For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --service_type_name
    optional    string    query    Cloud service type name. Fuzzy search is supported. Only prefix, suffix, and middle match are supported.
```

## Examples

1. Run `hcloud BSSINTL ListServiceTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListServiceTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "service_type_name": "value"
  }
}
```

```bash
hcloud BSSINTL ListServiceTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  service_types.[N].service_type_name
    string    Cloud service type name.
  service_types.[N].service_type_code
    string    Cloud service type code.
  service_types.[N].abbreviation
    string    Abbreviation of the cloud service type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service_types": [
    {
      "abbreviation": "WeLink",
      "service_type_code": "hws.service.type.workplace",
      "service_type_name": "HUAWEI CLOUD WeLink"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
