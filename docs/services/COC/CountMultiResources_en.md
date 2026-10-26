# CountMultiResources

Query the total number of various resources for a user.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resources/multi-count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CountMultiResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountMultiResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CountMultiResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
