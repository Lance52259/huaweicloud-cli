# ShowOrganizationConformancePackDetailedStatuses

View deployment status of a user's specific organization conformance packages.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/detailed-statuses`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --conformance_pack_name
    optional    string    query    Conformance package name
  --domain_id
    optional    string    query    Specifies the account ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --organization_conformance_pack_id
    optional    string    query    Organization conformance package ID.
  --state
    optional    string    query    Deployment status (case sensitive)
```

## Examples

1. Run `hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "domain_id": "value",
    "limit": 1,
    "marker": "value",
    "organization_conformance_pack_id": "value",
    "state": "value"
  }
}
```

```bash
hcloud Config ShowOrganizationConformancePackDetailedStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "statuses": [
    {
      "conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "conformance_pack_name": "org_conformance_pack_name-e35r",
      "created_at": "2023-01-17T09:38:26.165Z",
      "domain_id": "d02b7fa9d5a74e638c1402d0868f71fd",
      "error_message": "null,",
      "state": "CREATE_SUCCESSFUL",
      "updated_at": "2023-01-17T09:38:26.165Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
