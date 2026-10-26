# CheckDomainGroupRole

This API is used to query whether a user group in a domain has specific permissions.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `HEAD /v3/domains/{{domain_id}}/groups/{{group_id}}/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    ID of the domain to which a user group belongs
  --group_id
    required    string    path    User group ID
  --role_id
    required    string    path    Role ID
```

## Examples

```bash
hcloud ManageOneSCHCS CheckDomainGroupRole --cli-profile=profileName --domain_id=value --group_id=value --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
