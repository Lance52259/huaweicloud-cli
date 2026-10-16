# BatchCreateTags

This API is used to create or delete tags. Tags can be created or deleted in batches.
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/tag/v3.0/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --action
    required    string    body    Indicates the operation performed on the tag. The tag can be created or deleted.
  --tags.[N].key
    required    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --tags.[N].id
    optional    string    body    Indicates the tag ID. This parameter is reserved and not used at present.
  --tags.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed. This parameter is mandatory during creation.
```

## Examples

1. Run `hcloud ManageOneSCHCS BatchCreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS BatchCreateTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
