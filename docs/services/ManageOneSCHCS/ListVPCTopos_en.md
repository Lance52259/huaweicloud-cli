# ListVPCTopos

Query topology information in a specified VPC.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}/topos`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --vpc_id
    required    string    path    Indicates a VPC ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ListVPCTopos --cli-profile=profileName --vpc_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_info_list": [
    {
      "id": "2fc25601-a49d-4d95-ad24-6096d06903e9",
      "name": "network_291d",
      "status": "ACTIVE",
      "vlan": 26,
      "vm_info": [
        {
          "id": "cce18bb9-2b65-4de0-ac47-88481bbf685b",
          "name": "ecs-01",
          "nic_info": [
            {
              "ipv4": [
                "192.168.1.10"
              ],
              "ipv6": []
            }
          ],
          "status": "ACTIVE"
        }
      ]
    },
    {
      "id": "bbe18bb9-2b65-4de0-ac47-88481bbf619b",
      "name": "network_e2df",
      "status": "ACTIVE",
      "vlan": 25,
      "vm_info": []
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
