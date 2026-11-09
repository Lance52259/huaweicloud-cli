# CreateP2cVgw

This API is used to create a P2C VPN gateway.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Specifies an idempotence identifier.
  --p2c_vpn_gateway
    required    string    body    Specifies the p2c vpn gateway.
  --p2c_vpn_gateway.connect_subnet
    required    string    body    Specifies the ID of the VPC subnet used by the P2C VPN gateway.Standard UUID
  --p2c_vpn_gateway.vpc_id
    required    string    body    Specifies the ID of the VPC to which the P2C VPN gateway connects.Standard UUID
  --p2c_vpn_gateway.availability_zone_ids.[N]
    optional    array<string>    body    Specifies an availability zone by querying the list of available zones.If this parameter is not specified,the P2C VPN gateway automatically selects an available zone.
  --p2c_vpn_gateway.eip.bandwidth_name
    optional    string    body    Specifies the bandwidth name.
  --p2c_vpn_gateway.eip.bandwidth_size
    optional    integer    body    Specifies the bandwidth size in units of Mbit/s. When the flavor is Professional1, the value must not exceed 300.
  --p2c_vpn_gateway.eip.charge_mode
    optional    string    body    Specifies whether the billing is based on traffic or bandwidth.
     Value range:
     **bandwidth**: billed by bandwidth
     **traffic**: billed by traffic
  --p2c_vpn_gateway.eip.id
    optional    string    body    Specifies an EIP ID.
  --p2c_vpn_gateway.eip.type
    optional    string    body    Specifies the EIP type.
     The value can be **5_bgp** (dynamic BGP) or **5_sbgp** (static BGP).
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai1: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp and 5_sbgp
     China-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     LA-Santiago: 5_bgp
     LA-Sao Paulo1: 5_bgp
     LA-Mexico City1: 5_bgp
     LA-Buenos Aires1: 5_bgp
     LA-Lima1: 5_bgp
     LA-Santiago2: 5_bgp
    The configured value must be supported by the system.
  --p2c_vpn_gateway.enterprise_project_id
    optional    string    body    Specifies an enterprise project ID.
  --p2c_vpn_gateway.flavor
    optional    string    body    Specifies the specification of the P2C VPN gateway.
  --p2c_vpn_gateway.max_connection_number
    optional    integer    body    The maximum number of concurrent client connections, and it should not exceed the maximum connection limit of the specification.
  --p2c_vpn_gateway.name
    optional    string    body    Specifies the name of a P2C VPN gateway. The value is a string of 1 to 64 characters, including letters, digits, and underscores (_).
  --p2c_vpn_gateway.tags.[N].key
    optional    string    body    Specifies a tag key.
  --p2c_vpn_gateway.tags.[N].value
    optional    string    body    Specifies a tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN CreateP2cVgw --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN CreateP2cVgw --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "p2c_vpn_gateway": {
      "availability_zone_ids": [
        {}
      ],
      "connect_subnet": "string",
      "eip": {
        "bandwidth_name": "string",
        "bandwidth_size": 0,
        "charge_mode": "bandwidth",
        "id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
        "type": "5_bgp"
      },
      "enterprise_project_id": "string",
      "flavor": "Professional1",
      "max_connection_number": 0,
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vpc_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN CreateP2cVgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  p2c_vpn_gateway
    string    Specifies the p2c vpn gateway.
  p2c_vpn_gateway.id
    string    Specifies the ID of a P2C VPN gateway.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "p2c_vpn_gateway": {
    "id": "string"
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
