# BatchTagAction

This API is used to add or delete tags of the specified DB instance in batches.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action
    required    string    body    Specifies the operation identifier.Valid value:
    - create: indicates to add tags.
    - delete: indicates to delete tags.
  --tags.[N].key
    required    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be null or an empty string or contain spaces. Before verifying and using key, spaces are automatically filtered out.
    Character set: 0-9, A-Z, a-z, "_", "-", and "@".
  --tags.[N].value
    optional    string    body    Specifies the tag value. It contains a maximum of 43 Unicode characters, can be an empty string, and cannot contain spaces. Before verifying or using value, spaces are automatically filtered out.
    Character set: 0-9, A-Z, a-z, "_", "-", and "@".
    - If action is set to create, this parameter is mandatory.
    - If action is set to delete, this parameter is optional.
    NOTE
    If value is specified, tags are deleted by key and value. If value is not specified, tags are deleted by key.
```

## Examples

1. Run `hcloud GaussDBforNoSQL BatchTagAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL BatchTagAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL BatchTagAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
