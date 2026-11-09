# AddCustomIngressPort

This API is used to add an inbound port for a gateway. In the same gateway, a port can only support one protocol.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ingress_port
    required    integer    body    Inbound port number. The value ranges from 1024 to 49151.
  --protocol
    required    string    body    Custom inbound port protocol. 
    - HTTP: The inbound port uses HTTP. 
    - HTTPS: The inbound port uses HTTPS.
```

## Examples

```bash
hcloud APIG AddCustomIngressPort/v2 --cli-profile=profileName --project_id=value --instance_id=value --ingress_port=1 --protocol=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  ingress_port
    integer    Inbound port number. The value ranges from 1024 to 49151.
  ingress_port_id
    string    Inbound port ID.
  protocol
    string    Custom inbound port protocol. 
    - HTTP: The inbound port uses HTTP. 
    - HTTPS: The inbound port uses HTTPS.
  status
    string    The status of the custom inbound port. 
    - normal: The inbound port is normal. 
    - abnormal: The inbound port is abnormal and cannot be used.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "ingress_port": 8080,
  "ingress_port_id": "0ae98839d78043d8a6dff54d7cb096dc",
  "protocol": "HTTP",
  "status": "normal"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[protocol]"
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
