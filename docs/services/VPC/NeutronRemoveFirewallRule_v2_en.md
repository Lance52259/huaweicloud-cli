# NeutronRemoveFirewallRule

This interface is used to remove a network ACL rule from a network ACL policy. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}/remove_rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_policy_id
    required    string    path    Network ACL policy ID
  --firewall_rule_id
    required    string    body    ID of the ACL rule to be removed.
```

## Examples

```bash
hcloud VPC NeutronRemoveFirewallRule/v2 --cli-profile=profileName --firewall_policy_id=value --firewall_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Network ACL policy ID.
  name
    string    Network ACL policy name.
  description
    string    Network ACL policy description.
    The value can contain no more than 255 characters.
  firewall_rules.[N]
    array<string>    IDs of rules associated with the network ACL policy.
  audited
    boolean    Each time the policy or the associated rules are changed, this parameter will be set to False.
  public
    boolean    Whether the network ACL policy is visible to other network ACL policies.
    The value can be true (visible) and false (invisible).
  tenant_id
    string    ID of the project that is associated with the network ACL policy.
  project_id
    string    ID of the project that is associated with the network ACL policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audited": false,
  "description": "",
  "firewall_rules": [
    "b8243448-cb3c-496e-851c-dadade4c161b"
  ],
  "id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
  "name": "test-policy",
  "project_id": "23c8a121505047b6869edf39f3062712",
  "public": false,
  "tenant_id": "23c8a121505047b6869edf39f3062712"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
