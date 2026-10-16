# CountMultiResources

Query the total number of various resources for a user.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resources/multi-count`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vendor
    required    string    query    Vendor Source（Default RMS, can be filled as RMS/ALI/AWS）
  --is_resource
    optional    boolean    query    Is resource module
  --region_id
    optional    string    query    Region ID
  --view_id
    optional    string    query    View id,Required in view mode
```

## Examples

1. Run `hcloud COC CountMultiResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountMultiResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "is_resource": true,
    "region_id": "value",
    "vendor": "value",
    "view_id": "value"
  }
}
```

```bash
hcloud COC CountMultiResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].resource_type
    string    Resource Type
  data.[N].count
    integer    Resource Count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
