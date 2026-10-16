# NeutronShowFirewallPolicy

This API is used to query details about a specific network ACL policy. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_policy_id
    required    string    path    Network ACL policy ID
```

## Examples

```bash
hcloud VPC NeutronShowFirewallPolicy/v2 --cli-profile=profileName --firewall_policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  firewall_policy.audited
    boolean    Audit flag.
  firewall_policy.description
    string    Network ACL policy description.
  firewall_policy.firewall_rules.[N]
    array<string>    Rules referenced by the network ACL policy.
  firewall_policy.id
    string    Network ACL policy UUID.
  firewall_policy.name
    string    Network ACL policy name.
  firewall_policy.public
    boolean    Whether the network ACL policy can be shared by different tenants.
  firewall_policy.tenant_id
    string    Project ID
  firewall_policy.project_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_policy": {
    "audited": false,
    "description": "",
    "firewall_rules": [
      "3c0e6267-73df-4d9a-87a6-e226f2db2036"
    ],
    "id": "fed2d88f-d0e7-4cc5-bd7e-c495f67037b6",
    "name": "bobby_fwp1",
    "public": false,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
