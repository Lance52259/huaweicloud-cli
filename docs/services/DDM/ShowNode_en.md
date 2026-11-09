# ShowNode

This API is used to query details of a DDM instance node.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --node_id
    required    string    path    DDM node ID.
```

## Examples

```bash
hcloud DDM ShowNode --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datavolume_id
    string    Data disk ID.
  floating_ip
    string    Floating IP address of the node.
  group_id
    string    group ID
  name
    string    node name.
  node_id
    string    node ID.
  private_ip
    string    Private IP address of the node.
  res_subnet_ip
    string    IP address provided by the resource subnet.
  server_id
    string    VM ID
  status
    string    node status.
  subnet_id
    string    VM ID
  subnet_name
    string    Subnet name.
  systemvolume_id
    string    System disk ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datavolume_id": "30ade9fb-26de-4d1f-af08-c376974b9d86",
  "floating_ip": "100.65.78.158",
  "name": "BUG-ddm2-test_node_01",
  "node_id": "4a2b97b7f5e3462c9c78aae93b46ed83no09",
  "private_ip": "192.168.0.160",
  "res_subnet_ip": "172.16.15.224",
  "server_id": "8bd4d0bd-f63e-489a-95b6-50351f9657e6",
  "status": "normal",
  "systemvolume_id": "88d7de55-f886-4929-ae7c-04d842959700"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
