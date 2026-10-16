# ShowPrivateSnat

This API is used to query details about a specified SNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/snat-rules/{{snat_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snat_rule_id
    required    string    path    Specifies the SNAT rule ID.
```

## Examples

```bash
hcloud NAT ShowPrivateSnat --cli-profile=profileName --project_id=value --snat_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  snat_rule.id
    string    Specifies the SNAT rule ID.
  snat_rule.project_id
    string    Specifies the project ID.
  snat_rule.gateway_id
    string    Specifies the private NAT gateway ID.
  snat_rule.cidr
    string    Specifies the CIDR block that matches the SNAT rule.
    Constraints:
    - Either this parameter or virsubnet_id must be specified.
    - The CIDR block cannot be the same as that of an existing SNAT rule.
  snat_rule.virsubnet_id
    string    Specifies the ID of the subnet that matches the SNAT rule.
    Constraint: Either this parameter or cidr must be specified.
  snat_rule.description
    string    Provides supplementary information about the SNAT rule.
  snat_rule.transit_ip_associations.[N].transit_ip_id
    string    Specifies the ID of the transit IP address.
  snat_rule.transit_ip_associations.[N].transit_ip_address
    string    Specifies the transit IP address.
  snat_rule.created_at
    string    Specifies when the SNAT rule was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rule.updated_at
    string    Specifies when the SNAT rule was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rule.enterprise_project_id
    string    Specifies the enterprise project ID.
  snat_rule.status
    string    Specifies the SNAT rule status of a private NAT gateway.
    The value can be:
    - ACTIVE: The SNAT rule is running properly.
    - FROZEN: The SNAT rule is frozen.
    - INACTIVE: The SNAT rule is inactive.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "c8b21002-a594-414d-9585-2cc5963d4c3e",
  "snat_rule": {
    "cidr": "",
    "created_at": "2019-10-22T03:33:07",
    "description": "my_snat_rule02",
    "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
    "id": "8a522ff9-8158-494b-83cd-533b045700e6",
    "project_id": "cfa563efb77d4b6d9960781d82530fd8",
    "status": "ACTIVE",
    "transit_ip_associations": [
      {
        "transit_ip_address": "172.20.1.98",
        "transit_ip_id": "bbe7c2e7-3bad-445b-a067-b30acce66053"
      }
    ],
    "updated_at": "2019-10-22T03:33:07",
    "virsubnet_id": "95df1b88-d9bc-4edd-a808-a771dd4ded32"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
