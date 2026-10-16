# UpdateAuthorisation

This API is used to update an authorization.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/ccaas/authorisations/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --authorisation.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --authorisation.name
    optional    string    body    Instance name.
```

## Examples

1. Run `hcloud CC UpdateAuthorisation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateAuthorisation/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "authorisation": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC UpdateAuthorisation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorisation": {
    "cloud_connection_domain_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T08:03:51Z",
    "description": "description",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "instance_type": "vpc",
    "is_loaded_by_cloud_connection": true,
    "name": "",
    "project_id": "XXX",
    "region_id": "region_id",
    "status": "authorized",
    "updated_at": "2023-09-20T08:13:51Z"
  },
  "request_id": "7ef7cd8fc2d5140da1cd59eb2dd25a57"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
