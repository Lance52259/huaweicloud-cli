# ListOrganizationPolicyDetail

This API is used to query the organization policy delivery info of each account.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/organization-policies/{{organization_policy_id}}/policy-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --organization_policy_id
    required    string    path    Organizational policy ID.
```

## Examples

```bash
hcloud CBR ListOrganizationPolicyDetail --cli-profile=profileName --project_id=value --organization_policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].policy_id
    string    Policy ID
  policies.[N].domain_id
    string    Account ID
  policies.[N].project_id
    string    Project ID
  policies.[N].status
    string    Status
  count
    integer    Number of members in the organization policy status
  limit
    integer    Number of records displayed on each page
  offset
    integer    Offset where the query starts
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "limit": 1000,
  "offset": 0,
  "policies": [
    {
      "domain_id": "0ab4d110dc00d5ba0f5ac0103d5ebf60",
      "policy_id": "680032b4-493f-4486-81ab-1d068c92da6b",
      "project_id": "ab994a04599c4c46a1e946c328b55ee2",
      "status": "available"
    },
    {
      "domain_id": "0ab4d110dc00d5ba0f5ac0103d5ebf60",
      "policy_id": "556d25b7-f3c7-4f61-a096-be74bb797056",
      "project_id": "c5a1f68f1c664c9189c2cc2956138b9a",
      "status": "available"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
