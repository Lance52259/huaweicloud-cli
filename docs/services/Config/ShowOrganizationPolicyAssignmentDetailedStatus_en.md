# ShowOrganizationPolicyAssignmentDetailedStatus

This API is used to querying details about the assignment statuses of each member account in an organization.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/organizations/{{organization_id}}/policy-assignment-detailed-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --organization_id
    required    string    path    Specifies the organization ID.
  --domain_id
    optional    string    query    Specifies the account ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --organization_policy_assignment_id
    optional    string    query    Specifies the organization assignment id.
  --organization_policy_assignment_name
    optional    string    query    Specifies the organization assignment name.
  --status
    optional    string    query    Specifies the assignment status of the member account. The value is case sensitive.
```

## Examples

1. Run `hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "marker": "value",
    "organization_policy_assignment_id": "value",
    "organization_policy_assignment_name": "value",
    "status": "value"
  }
}
```

```bash
hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --cli-profile=profileName --cli-jsonInput=request.json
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
    "next_marker": "CAESIGQwMmI3ZmE5ZDVhNzRlNjM4YzE0MDJkMDg2OGY3MWZkGgTnpS5u"
  },
  "value": [
    {
      "created_at": "2023-01-17T09:38:26.165Z",
      "domain_id": "3fd23817bd85480e8dc4f520075de348",
      "error_code": "null,",
      "error_message": "null,",
      "member_account_policy_assignment_status": "CREATE_SUCCESSFUL",
      "policy_assignment_id": "63c79416e34d812e56d3e2fc",
      "policy_assignment_name": "allowed-images-by-id",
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
