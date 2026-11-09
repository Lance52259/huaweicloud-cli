# ShowPublicIp

Get the Elastic Public IP information bound to the DDM instance

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/public-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance id
  --limit
    optional    integer    query    query
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DDM ShowPublicIp --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  public_ip_list.[N].binding_entity_id
    string    The entity ID of the bound Elastic Public IP.
  public_ip_list.[N].binding_entity_name
    string    The entity name to which the elastic public IP is bound.
  public_ip_list.[N].binding_entity_type
    string    The type of entity to bind the elastic public IP to (currently only supports binding to a node).
  public_ip_list.[N].group_id
    string    Elastic Public IP Binding Group ID.
  public_ip_list.[N].id
    string    The unique identifier of the Elastic Public IP.
  public_ip_list.[N].private_ip
    string    Private IP address bound to an Elastic Public IP.
  public_ip_list.[N].public_ip
    string    The address of the Elastic Public IP.
  public_ip_list.[N].type
    string    Types of elastic public IPs.
  total_count
    integer    total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "public_ip_list": [
    {
      "binding_entity_id": "b25495e4cbc14fa4a3869bb7f9c8ff58no09",
      "binding_entity_name": "ddm-test-000201_node_01",
      "binding_entity_type": "node",
      "group_id": "b2018d680f5146099251bccc0b82845cgr09",
      "id": "243a21f1-2e34-4240-b0aa-53236badb84a",
      "private_ip": "172.16.0.147",
      "public_ip": "10.154.217.126",
      "type": "5_bgp"
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
