# ShowContainerNetworkInfo

This API is used to query the network information of a container cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/{{cluster_id}}/network-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowContainerNetworkInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  mode
    string    Network model
  vpc
    string    VPC Id
  subnet
    string    Network ID
  security_group
    string    Security group
  ipv4_cidr
    string    IPv4 Service CIDR Block
  cidrs
    string    Container network segment
  kube_proxy_mode
    string    Service forwarding mode.
      - iptables
      - ipvs
  is_support_egress
    boolean    Whether egress rules can be configured. Its value can be **true** or **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cidrs": "172.16.0.0/16",
  "ipv4_cidr": "10.247.0.0/16",
  "is_support_egress": true,
  "kube_proxy_mode": "iptables",
  "mode": "overlay_l2",
  "security_group": "d98814a4-3fce-4338-9ca5-7c0dbf263d07",
  "subnet": "61f87ddd-553e-42c2-bb4d-a85c52335b06",
  "vpc": "08b0cbf3-058d-492d-a5fe-2a74110e6e66"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
