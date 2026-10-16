# DeleteCustomIngressPort

This API is used to delete an inbound port of a gateway, not including ports 80 and 443.

- Service: APIG (APIG)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports/{{ingress_port_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ingress_port_id
    required    string    path    Gateway inbound port ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG DeleteCustomIngressPort/v2 --cli-profile=profileName --project_id=value --ingress_port_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[ingress_port_id]"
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
