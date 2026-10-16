# AttachDryRunPolicy

This API is used to attach a dry-run policy to the root, an OU, or an individual account. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/dry-run-policies/{{policy_id}}/attach`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Unique ID of the policy.
  --entity_id
    required    string    body    Unique ID of the root, OU, or account.
```

## Examples

```bash
hcloud Organizations AttachDryRunPolicy --cli-profile=profileName --policy_id=value --entity_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
