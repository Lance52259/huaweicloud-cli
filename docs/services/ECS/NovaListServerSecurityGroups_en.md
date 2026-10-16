# NovaListServerSecurityGroups

This API is used to query security groups for a specified ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/os-security-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaListServerSecurityGroups --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  security_groups.[N].description
    string    Specifies information about a security group. It must contain 0 to 255 characters.
  security_groups.[N].id
    string    Specifies the security group ID in UUID format.
  security_groups.[N].name
    string    Specifies the security group name. It must contain 0 to 255 characters.
  security_groups.[N].tenant_id
    string    Specifies the tenant or project ID.
  security_groups.[N].rules.[N].from_port
    integer    Specifies the start port number. The value ranges from 1 to 65,535 and cannot be greater than to_port.
    
    When ip_protocol is icmp, this parameter specifies a port type with a length from 0 to 255 characters.
  security_groups.[N].rules.[N].group.name
    string    Specifies the name of the peer security group.
  security_groups.[N].rules.[N].group.tenant_id
    string    Specifies the ID of the tenant of the peer security group.
  security_groups.[N].rules.[N].id
    string    Specifies the security group rule ID in UUID format.
  security_groups.[N].rules.[N].ip_protocol
    string    Specifies the protocol type or the IP protocol number. The value can be icmp, tcp, udp, or the IP protocol number.
  security_groups.[N].rules.[N].ip_range.cidr
    string    Specifies the peer IP segment in CIDR format.
  security_groups.[N].rules.[N].parent_group_id
    string    Specifies the associated security group ID in UUID format.
  security_groups.[N].rules.[N].to_port
    integer    Specifies the stop port number. The value ranges from 1 to 65,535 and cannot be less than from_port.
    
    When ip_protocol is icmp, it specifies the code. The value ranges from 0 to 255. If both from_port and to_port are -1, any ICMP packet can be transmitted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_groups": [
    {
      "description": "default",
      "id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
      "name": "default",
      "rules": [
        {
          "from_port": null,
          "group": {
            "name": "default",
            "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
          },
          "id": "bb3cc988-e06a-49f6-b668-600e8bf193ee",
          "ip_protocol": null,
          "ip_range": {},
          "parent_group_id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
          "to_port": null
        },
        {
          "from_port": null,
          "group": {
            "name": "default",
            "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
          },
          "id": "f9371051-d7e1-4be4-8748-77b1e0913730",
          "ip_protocol": null,
          "ip_range": {},
          "parent_group_id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
          "to_port": null
        }
      ],
      "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
    },
    {
      "description": "desc-sg",
      "id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
      "name": "test-sg",
      "rules": [
        {
          "from_port": 200,
          "group": {},
          "id": "3330120d-bbd1-4a73-bda9-0196a84d5670",
          "ip_protocol": "tcp",
          "ip_range": {
            "cidr": "0.0.0.0/0"
          },
          "parent_group_id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
          "to_port": 400
        },
        {
          "from_port": 201,
          "group": {},
          "id": "b550c9a6-970a-462d-984e-265e88020818",
          "ip_protocol": "tcp",
          "ip_range": {
            "cidr": "0.0.0.0/0"
          },
          "parent_group_id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
          "to_port": 400
        }
      ],
      "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
