# ShowAgencyPolicy

Query retractable agency policy

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/agency/{{agency_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. Default en-us.
  --agency_name
    required    string    path    Agency name. Currently only supports RDSAccessProjectResource.
```

## Examples

```bash
hcloud RDS ShowAgencyPolicy --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_existed
    boolean    Whether the agency exists.
  name
    string    Agency name.
  roles
    array    List of agency roles.
  roles.description
    string    Role description.
  roles.name
    string    Role name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_existed": true,
  "name": "RDSAccessProjectResource",
  "roles": [
    {
      "description": "Agency permissions for DBS Service.",
      "name": "DBS AgencyPolicy"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
