# NeutronUpdateFirewallGroup

This API is used to update a network ACL. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/fwaas/firewall_groups/{{firewall_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_group_id
    required    string    path    Network ACL ID
  --firewall_group.admin_state_up
    optional    boolean    body    Whether the network ACL is controlled by the administrator.
  --firewall_group.description
    optional    string    body    Network ACL description.
    The value can contain no more than 255 characters.
  --firewall_group.egress_firewall_policy_id
    optional    string    body    Network ACL policy for outbound traffic.
  --firewall_group.ingress_firewall_policy_id
    optional    string    body    Network ACL policy for inbound traffic.
  --firewall_group.name
    optional    string    body    Network ACL name.
    The value can contain no more than 255 characters.
  --firewall_group.ports.[N]
    optional    array<string>    body    Ports associated with the network ACL.
    The value must be the port ID of the distributed router.
```

## Examples

1. Run `hcloud VPC NeutronUpdateFirewallGroup/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateFirewallGroup/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "firewall_group": {
      "admin_state_up": true,
      "description": "value",
      "egress_firewall_policy_id": "value",
      "ingress_firewall_policy_id": "value",
      "name": "value",
      "ports": [
        {}
      ]
    }
  },
  "path": {
    "firewall_group_id": "value"
  }
}
```

```bash
hcloud VPC NeutronUpdateFirewallGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    "description": "",
    "egress_firewall_policy_id": "53f36c32-db25-4856-a0ba-e605fd88c5e9",
    "id": "0415f554-26ed-44e7-a881-bdf4e6216e38",
    "ingress_firewall_policy_id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
    "name": "",
    "ports": [
      "c133f2bf-6937-4416-bb17-012e1be5cd2d"
    ],
    "public": false,
    "status": "PENDING_UPDATE",
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
