# CreateServiceAgency

This API is used to create an agency based on the role and scope in the body and assign the policy to the agency.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --organizations.[N].account_id
    optional    string    body    Role ID.
  --organizations.[N].organization_id
    optional    string    body    Role ID.
  --role_descriptions.[N].description
    optional    string    body    Description.
  --role_descriptions.[N].display_name
    optional    string    body    Role name.
  --role_descriptions.[N].id
    optional    string    body    Role ID.
  --role_descriptions.[N].role_description
    optional    string    body    Role description.
  --role_descriptions.[N].scope
    optional    string    body    Role scope.
```

## Examples

1. Run `hcloud SecMaster CreateServiceAgency/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateServiceAgency/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "organizations": [
      {
        "account_id": "value",
        "organization_id": "value"
      }
    ],
    "role_descriptions": [
      {
        "description": "value",
        "display_name": "value",
        "id": "value",
        "role_description": "value",
        "scope": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateServiceAgency/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "csb.00180005",
  "error_msg": "Do not have the permission to create agency details. Ask the administrator to add the iam:agencies:createAgency permission."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "csb.00180001",
  "error_msg": "The system is busy. Please try again later."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
