# BatchDeletePtrRecords

This API is used to delete PTR records in batches. This is an atomic operation. All PTR records are either deleted completely or not deleted at all.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/reverse/floatingips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --floatingip_ids.[N]
    optional    array<string>    body    ID list of PTR records to be deleted.
    You can specify a maximum of 50 IDs.
```

## Examples

1. Run `hcloud DNS BatchDeletePtrRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchDeletePtrRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "floatingip_ids": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchDeletePtrRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
