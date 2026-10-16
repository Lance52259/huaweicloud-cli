# ShowQuota

Query network resource quotas of a tenant. The network resources include VPCs, subnets, security groups, security group rules, EIPs, and VPNs. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    Filter quotas based on the type value.
    The value can be vpc, subnet, securityGroup, securityGroupRule, publicIp, vpn, vpngw, vpcPeer, firewall, shareBandwidth, shareBandwidthIP, loadbalancer, listener, physicalConnect, virtualInterface, vpcContainRoutetable, and routetableContainRoutes.
```

## Examples

```bash
hcloud VPC ShowQuota/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Filter quotas based on the type value.
    The value can be vpc, subnet, securityGroup, securityGroupRule, publicIp, vpn, vpngw, vpcPeer, firewall, shareBandwidth, shareBandwidthIP, loadbalancer, listener, physicalConnect, virtualInterface, vpcContainRoutetable, and routetableContainRoutes.
  quotas.resources.[N].used
    integer    Number of created resources.
    
    The value ranges from 0 to the value of quota.
  quotas.resources.[N].quota
    integer    Maximum quota values for the resources.
    
    The value ranges from the default quota value to the maximum quota value.
  quotas.resources.[N].min
    integer    Minimum quota value allowed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "min": 0,
        "quota": 150,
        "type": "vpc",
        "used": 4
      },
      {
        "min": 0,
        "quota": 400,
        "type": "subnet",
        "used": 5
      },
      {
        "min": 0,
        "quota": 100,
        "type": "securityGroup",
        "used": 1
      },
      {
        "min": 0,
        "quota": 5000,
        "type": "securityGroupRule",
        "used": 6
      },
      {
        "min": 0,
        "quota": 10,
        "type": "publicIp",
        "used": 2
      },
      {
        "min": 0,
        "quota": 5,
        "type": "vpn",
        "used": 0
      },
      {
        "min": 0,
        "quota": 2,
        "type": "vpngw",
        "used": 0
      },
      {
        "min": 0,
        "quota": 50,
        "type": "vpcPeer",
        "used": 0
      },
      {
        "min": 0,
        "quota": 200,
        "type": "firewall",
        "used": 0
      },
      {
        "min": 0,
        "quota": 5,
        "type": "shareBandwidth",
        "used": 0
      },
      {
        "min": 0,
        "quota": 20,
        "type": "shareBandwidthIP",
        "used": 0
      },
      {
        "min": 0,
        "quota": 10,
        "type": "loadbalancer",
        "used": 0
      },
      {
        "min": 0,
        "quota": 10,
        "type": "listener",
        "used": 0
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
