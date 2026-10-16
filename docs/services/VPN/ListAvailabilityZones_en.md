# ListAvailabilityZones

This API is used to query the AZs of VPN gateways.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-gateways/availability-zones`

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
hcloud VPN ListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zones
    string    Specifies the availability zones.
  availability_zones.Professional1-NonFixedIP
    string    Specifies the Professional1-NonFixedIP gateway Specifications.
  availability_zones.Professional1-NonFixedIP.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.Professional1-NonFixedIP.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  availability_zones.Professional2-NonFixedIP
    string    Specifies the Professional2-NonFixedIP gateway Specifications.
  availability_zones.Professional2-NonFixedIP.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.Professional2-NonFixedIP.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  availability_zones.basic
    string    Specifies the basic gateway Specifications.
  availability_zones.basic.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.basic.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  availability_zones.gm
    string    Specifies the GM gateway Specifications.
  availability_zones.gm.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.gm.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  availability_zones.professional1
    string    Specifies the professional1 gateway Specifications.
  availability_zones.professional1.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.professional1.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  availability_zones.professional2
    string    Specifies the professional2 gateway Specifications.
  availability_zones.professional2.er
    array    Specifies the list of AZs for VPN gateways associated with enterprise routers.
  availability_zones.professional2.vpc
    array    Specifies the list of AZs for VPN gateways associated with VPCs.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": {
    "Professional1-NonFixedIP": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "Professional2-NonFixedIP": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "basic": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "gm": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "professional1": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "professional2": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    }
  },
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
