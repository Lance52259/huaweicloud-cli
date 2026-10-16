# DisassociateVaultPolicy

This API is used to unbind a vault from a policy.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/{{vault_id}}/dissociatepolicy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Vault ID
  --policy_id
    required    string    body    Policy ID
```

## Examples

```bash
hcloud CBR DisassociateVaultPolicy --cli-profile=profileName --project_id=value --vault_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dissociate_policy.destination_vault_id
    string    Vault ID of the destination region. This parameter is available only when a replication policy is configured.
  dissociate_policy.policy_id
    string    Configured policy ID
  dissociate_policy.vault_id
    string    Vault ID for configuring the policy ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dissociate_policy": {
    "policy_id": "7075c397-25a0-43e2-a83a-bb16eaca3ee5",
    "vault_id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
