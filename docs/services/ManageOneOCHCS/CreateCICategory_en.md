# CreateCICategory

A created resource category must belong to a top-level resource category. Top-level resource categories are preconfigured in the system.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|5 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/cmdb/v1/categories`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --displayName.en_US
    required    string    body    English information.
  --displayName.zh_CN
    required    string    body    Chinese information.
  --key
    required    string    body    Key of a category, which is the unique identifier of a category. The value contains a maximum of 200 characters.
  --parentKey
    required    string    body    Key of the parent category. The value contains a maximum of 200 characters.
  --id
    optional    integer    body    Resource category ID. This parameter is not required during resource category creation.
  --preset
    optional    boolean    body    Whether a group is a preset group. This parameter is not required during resource category creation.
```

## Examples

1. Run `hcloud ManageOneOCHCS CreateCICategory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateCICategory --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "id": 1,
    "key": "value",
    "parentKey": "value",
    "preset": true
  }
}
```

```bash
hcloud ManageOneOCHCS CreateCICategory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 2
}
```

## Common Error Codes

No built-in error code data for this service.
