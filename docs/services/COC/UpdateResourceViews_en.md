# UpdateResourceViews

Update CMDB Cross-Account Resource View.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/resource/views/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    view id.
  --name
    required    string    body    view name.
  --organization_unit_ids.[N]
    required    array<string>    body    organizational unit id.
  --resource_types.[N]
    required    array<string>    body    resource type list.
  --view_type
    required    string    body    view type.
  --domain_ids.[N]
    optional    array<string>    body    The list consists of tenant account IDs included in the view.
  --organization_id
    optional    string    body    organization id.
```

## Examples

1. Run `hcloud COC UpdateResourceViews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateResourceViews --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domain_ids": [
      {}
    ],
    "name": "value",
    "organization_id": "value",
    "organization_unit_ids": [
      {}
    ],
    "resource_types": [
      {}
    ],
    "view_type": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateResourceViews --cli-profile=profileName --cli-jsonInput=request.json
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
