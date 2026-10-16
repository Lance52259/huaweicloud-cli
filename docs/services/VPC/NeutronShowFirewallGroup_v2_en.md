# NeutronShowFirewallGroup

This API is used to query details about a specific network ACL. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_groups/{{firewall_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_group_id
    required    string    path    Network ACL ID
```

## Examples

```bash
hcloud VPC NeutronShowFirewallGroup/v2 --cli-profile=profileName --firewall_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  firewall_group.id
    string    Network ACL ID.
  firewall_group.name
    string    Network ACL name.
    The value can contain no more than 255 characters.
  firewall_group.description
    string    Network ACL description.
    The value can contain no more than 255 characters.
  firewall_group.admin_state_up
    boolean    Whether the network ACL is controlled by the administrator.
  firewall_group.egress_firewall_policy_id
    string    ID of the outbound network ACL policy.
  firewall_group.ingress_firewall_policy_id
    string    ID of the inbound network ACL policy.
  firewall_group.ports.[N]
    array<string>    Ports associated with the network ACL.
  firewall_group.public
    boolean    Whether the network ACL can be shared by different tenants.
    The value can be true or false.
  firewall_group.status
    string    Network ACL status.
  firewall_group.tenant_id
    string    ID of the project that is associated with the network ACL.
  firewall_group.project_id
    string    ID of the project that is associated with the network ACL.
  firewall_group.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  firewall_group.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_group": {
    "admin_state_up": true,
    "created_at": "2018-09-12T08:24:14",
    "description": "test",
    "egress_firewall_policy_id": null,
    "id": "a504a4cf-9300-40e0-b2d4-649bd157c55a",
    "ingress_firewall_policy_id": "fed2d88f-d0e7-4cc5-bd7e-c495f67037b6",
    "name": "bobby_fwg1",
    "ports": [
      "16e6d779-15e9-48fb-abc5-b86457792a15"
    ],
    "public": false,
    "status": "ACTIVE",
    "tenant_id": "23c8a121505047b6869edf39f3062712",
    "updated_at": "2018-09-12T08:24:14"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
