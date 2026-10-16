# CountMultiCloudResources

Query the total number of resources a user has on cloud providers (Alibaba Cloud, AWS, Azure, and HCS).

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/multicloud-resources/count`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vendor
    required    string    query    Cloud Service Provider Types
  --name_list
    optional    array<string>    query    Resource Name
  --region_id_list
    optional    array<string>    query    list composed of the IDs of associated regions
  --resource_id_list
    optional    array<string>    query    The list composed of resource IDs selected by the user
  --type
    optional    string    query    Resource Type
```

## Examples

1. Run `hcloud COC CountMultiCloudResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountMultiCloudResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "name_list": [
      "value1"
    ],
    "region_id_list": [
      "value1"
    ],
    "resource_id_list": [
      "value1"
    ],
    "type": "value",
    "vendor": "value"
  }
}
```

```bash
hcloud COC CountMultiCloudResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    integer    Number of cloud resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
