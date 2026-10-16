# CreateAgency

This API is used to create an agency.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/agencies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Agency.
  --metadata.name
    required    string    body    Agency name. Fixed value: cae_trust.
  --metadata.missing_roles.[N]
    optional    array<string>    body    List of missing agency permissions.
  --metadata.roles.[N]
    optional    array<string>    body    List of existing agency permissions.
```

## Examples

1. Run `hcloud CAE CreateAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateAgency --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "missing_roles": [
        {}
      ],
      "name": "value",
      "roles": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
