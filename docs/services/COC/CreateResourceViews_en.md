# CreateResourceViews

Create CMDB cross-account resource view.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/resource/views`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    view name.
  --organization_unit_ids.[N]
    required    array<string>    body    organizational unit id.
  --resource_types.[N]
    required    array<string>    body    resource type list.
  --view_type
    required    string    body    view type.
  --organization_id
    optional    string    body    organization id.
```

## Examples

1. Run `hcloud COC CreateResourceViews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateResourceViews --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "organization_id": "value",
    "organization_unit_ids": [
      {}
    ],
    "resource_types": [
      {}
    ],
    "view_type": "value"
  }
}
```

```bash
hcloud COC CreateResourceViews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    view id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "686b63cb101fbf1cdab37803"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
