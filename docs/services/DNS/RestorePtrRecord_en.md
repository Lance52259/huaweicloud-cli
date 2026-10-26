# RestorePtrRecord

This API is used to restore the PTR record of an EIP to the default value.

- Service: DNS (DNS)
- API Version: v2
- Request: `PATCH 03 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --floatingip_id
    required    string    path    EIP ID.
  --region
    required    string    path    Region of the zone.
  --ptrdname
    required    object    body    The zone of the PTR record. Set it to **null**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS RestorePtrRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS RestorePtrRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ptrdname": "value"
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS RestorePtrRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
