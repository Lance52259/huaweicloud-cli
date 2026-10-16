# UpdateResourceTags

Updating Resource Tags.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/script/{{resource_type}}/{{resource_id}}/tags/update`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type:
    - coc:script
  --tags.[N].key
    optional    string    body    Indicates the key of the tag.
  --tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. Run `hcloud COC UpdateResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateResourceTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud COC UpdateResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    The script ID returned by the system for updating the resource label specified in the script.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SC2023102521xxxxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
