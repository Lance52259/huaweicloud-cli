# CreateWorkOrder

Create process instances.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/workorder/v3.0/workorders`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --id
    required    string    body    Service ID, which is globally unique.
  --order_title
    required    string    body    Process instance title.
  --process_id
    required    string    body    Process ID.
  --type
    required    string    body    Current request type. The value is service.
  --app_id
    optional    string    body    Application ID.
  --description
    optional    string    body    Description.
  --is_default
    optional    integer    body    Whether a field attribute is preset. The value 1 indicates that the field attribute is preset and the value 0 indicates that the field attribute is not preset.
  --order_title_en
    optional    string    body    Process instance english title.
  --order_variables.[N].is_modify
    optional    boolean    body    is modify.
  --order_variables.[N].key
    optional    string    body    Variable name.
  --order_variables.[N].value
    optional    string    body    Variable value.
  --organization_id
    optional    string    body    Indicates the ID of the organization to which workorder belongs.
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateWorkOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateWorkOrder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_id": "value",
    "description": "value",
    "id": "value",
    "is_default": 1,
    "order_title": "value",
    "order_title_en": "value",
    "order_variables": [
      {
        "is_modify": true,
        "key": "value",
        "value": "value"
      }
    ],
    "organization_id": "value",
    "process_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateWorkOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "20240708171035133224",
  "process_instance_id": "cae977bf-5a02-4601-89c3-646e5eb732cb"
}
```

## Common Error Codes

No built-in error code data for this service.
