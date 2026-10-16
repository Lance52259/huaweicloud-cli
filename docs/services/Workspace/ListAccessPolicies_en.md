# ListAccessPolicies

Queries an access policy.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/access-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_control_type
    optional    string    query    Access control policy type.
    - **ACCESS_TYPE**: access type
    - **IP_WHITE_LIST**: IP address whitelist
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 100 and defaults to 100.
  --offset
    optional    integer    query    Offset. The value ranges from 0 to 99 and defaults to 0.
```

## Examples

```bash
hcloud Workspace ListAccessPolicies --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N]
    array<string>    Response for querying an access policy.
  total
    integer    Total number of policies.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "blacklist_type": "INTERNET",
      "create_time": "2022-10-24T17:24:56.000+00:00",
      "policy_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "policy_name": "PRIVATE_ACCESS"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
