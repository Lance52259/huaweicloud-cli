# DeleteAlias

Delete an alias.

- Service: KMS (KMS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/kms/aliases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --aliases.[N]
    required    array<string>    body    Alias to be deleted
  --key_id
    required    string    body    Key ID associated to the alias
```

## Examples

1. Run `hcloud KMS DeleteAlias --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DeleteAlias --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aliases": [
      {}
    ],
    "key_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS DeleteAlias --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
