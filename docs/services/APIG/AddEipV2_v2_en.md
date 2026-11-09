# AddEipV2

This API is used to bind an EIP to a dedicated gateway or update the EIP bound to a dedicated gateway (only available for LVS gateways).

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/eip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --eip_id
    optional    string    body    EIP ID.
```

## Examples

```bash
hcloud APIG AddEipV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eip_address
    string    EIP.
  eip_id
    string    EIP ID.
  eip_ipv6_address
    string    EIP (IPv6).
  eip_status
    string    EIP status.
    - FREEZED: The EIP is frozen.
    - BIND_ERROR: The EIP fails to be bound.
    - BINDING: The EIP is being bound.
    - PENDING_DELETE: The EIP is being released.
    - PENDING_CREATE: The EIP is being created.
    - NOTIFYING: The EIP is being created.
    - NOTIFY_DELETE: The EIP is being released.
    - PENDING_UPDATE: The EIP is being updated.
    - DOWN: The EIP has not been bound.
    - ACTIVE: The EIP has been bound.
    - ELB: The EIP has been bound to a load balancer.
    - VPN: The EIP has been bound to a VPN.
    - ERROR: The EIP is failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eip_address": "xxx.xxx.xxx.xxx",
  "eip_id": "85392b45-685c-4f77-b19a-14ad875b8190",
  "eip_status": "ACTIVE"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[eip_id]"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
