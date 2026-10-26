# BatchDeletePtrRecords

This API is used to delete PTR records in batches. This is an atomic operation. All PTR records are either deleted completely or not deleted at all.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/reverse/floatingips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --floatingip_ids.[N]
    optional    array<string>    body    ID list of PTR records to be deleted.
    You can specify a maximum of 50 IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchDeletePtrRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchDeletePtrRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "floatingip_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchDeletePtrRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
