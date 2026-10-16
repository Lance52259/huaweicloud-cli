# BindPublicGateway

This API is used to bind a public gateway to a node in a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-gateway`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    required    string    path    **Definition**
    ID of the node to which the public gateway rule is to be bound.
    **Constraints**
    Select the mongos node for a cluster instance and the primary or secondary node for a replica set instance.
    **Range**
    N/A
    **Default Value**
    N/A
  --external_service_port
    required    integer    body    **Definition**
    Port of the EIP for providing services for external systems.
    **Constraints**
    N/A
    **Range**
    1 to 65535
    **Default Value**
    N/A
  --nat_gateway_id
    required    string    body    **Definition**
    ID of the public NAT gateway. You can call the API for Querying Public NAT Gateways to obtain the value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --public_ip_id
    required    string    body    **Definition**
    EIP ID. You can call the API for Querying EIPs to obtain the value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud DDS BindPublicGateway --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS BindPublicGateway --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "external_service_port": 1,
    "nat_gateway_id": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS BindPublicGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  instance_name
    string    **Definition**
    Instance name.
    **Range**
    N/A
  node_id
    string    **Definition**
    Node ID.
    **Range**
    N/A
  node_name
    string    **Definition**
    Node name.
    **Range**
    N/A
  nat_gateway_id
    string    **Definition**
    ID of the public NAT gateway.
    **Range**
    N/A
  public_ip_id
    string    **Definition**
    EIP ID.
    **Range**
    N/A
  external_service_port
    integer    **Definition**
    Port of the EIP for providing services for external systems.
    **Range**
    1 to 65535
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "external_service_port": 8635,
  "instance_id": "9136fd2a9fcd405ea4674276ce36dae8in02",
  "instance_name": "dds-4352",
  "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
  "node_id": "52a4c096bb1f455d8d866956a959519eno02",
  "node_name": "dds-4352_replica_node_1",
  "public_ip_id": "45da4782-e0c8-4aa4-a290-b8740014f710"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
