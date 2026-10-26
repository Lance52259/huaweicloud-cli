# AttachEip

This API is used to bind an EIP to a node in a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/nodes/{{node_id}}/bind-eip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Specifies the ID of the node to which the EIP is to be bound.
    - Select the mongos node in a cluster instance.
    - Select the primary or secondary node in a replica set instance.
    - Select the primary node in a single node instance.
  --public_ip
    required    string    body    Specifies the EIP
  --public_ip_id
    required    string    body    Specifies the ID of the EIP
```

## Examples

```bash
hcloud DDS AttachEip --cli-profile=profileName --project_id=value --node_id=value --public_ip=value --public_ip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the job ID.
  node_id
    string    Indicates the node ID.
  node_name
    string    Indicates the node name.
  public_ip_id
    string    Indicates the ID of the EIP.
  public_ip
    string    Indicates the EIP.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
