# ApplyInternet

Enables network access.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/internet`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ApplyInternet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ApplyInternet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_size": 0,
    "eip_charge_mode": "string",
    "eip_name": "string",
    "eip_type": "string",
    "enterprise_project_id": "string",
    "nat_id": "string",
    "nat_name": "string",
    "nat_spec": "string",
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ApplyInternet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
