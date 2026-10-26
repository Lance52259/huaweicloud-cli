# ShowDasCloudDbaPrice

Open quota inquiry

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/clouddba/inquiry-price`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DAS ShowDasCloudDbaPrice --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  base_price
    number    Base price
  original_base_price
    number    Original base price
  storage_price
    number    Storage price
  original_storage_price
    number    Original storage price
  dump_price
    number    Dump price
  original_dump_price
    number    Original dump price
  measure_id
    integer    Measurement unit identifier,1 yuan
  currency
    string    Currencies, such as CNY
  configure_price
    number    The configuration cost
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "base_price": 0,
  "configure_price": 0,
  "currency": "string",
  "dump_price": 0,
  "measure_id": 0,
  "original_base_price": 0,
  "original_dump_price": 0,
  "original_storage_price": 0,
  "storage_price": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
