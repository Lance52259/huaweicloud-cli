# CheckDomainGroupRole

This API is used to query whether a user group in a domain has specific permissions.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `HEAD /v3/domains/{{domain_id}}/groups/{{group_id}}/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
