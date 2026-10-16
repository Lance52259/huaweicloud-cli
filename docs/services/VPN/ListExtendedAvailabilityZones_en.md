# ListExtendedAvailabilityZones

Querying VPN gateway AZs

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5.1/{{project_id}}/vpn-gateways/availability-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPN ListExtendedAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zones
    array    Specifies the availability zones
  availability_zones.available_specs
    array    Specifies the vpn gateway specifications of availability zones
  availability_zones.available_specs.attachment_type
    string    attachment type
  availability_zones.available_specs.flavor
    string    VPN gateway flavor
  availability_zones.available_specs.ip_version
    string    IP version of VPN gateway
  availability_zones.name
    string    AZ name
  availability_zones.public_border_group
    string    common boundary group
  request_id
    string    request id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": [
    {
      "available_specs": [
        {
          "attachment_type": "string",
          "flavor": "string",
          "ip_version": "string"
        }
      ],
      "name": "string",
      "public_border_group": "string"
    }
  ],
  "request_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
