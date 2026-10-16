# ApplyInternet

Enables network access.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/internet`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_size
    required    integer    body    Bandwidth size.
  --eip_charge_mode
    required    string    body    Billed by traffic or bandwidth.
  --nat_spec
    required    string    body    Public NAT gateway specifications. **1**: small; **2**: medium; **3**: large; **4**: extra-large.
  --subnet_id
    required    string    body    Subnet ID.
  --vpc_id
    required    string    body    VPC ID.
  --eip_name
    optional    string    body    EIP name, which defaults to **eip-workspace**.
  --eip_type
    optional    string    body    EIP type. Options: **5_bgp** (default, dynamic BGP) and **5_sbgp** (static BGP)(tag:HWS).
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --nat_id
    optional    string    body    NAT gateway ID. If the ID is specified, the corresponding NAT gateway is used. If not, create one.
  --nat_name
    optional    string    body    NAT gateway name, which defaults to **nat-workspace**.
```

## Examples

1. Run `hcloud Workspace ApplyInternet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ApplyInternet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth_size": 1,
    "eip_charge_mode": "value",
    "eip_name": "value",
    "eip_type": "value",
    "enterprise_project_id": "value",
    "nat_id": "value",
    "nat_name": "value",
    "nat_spec": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ApplyInternet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
