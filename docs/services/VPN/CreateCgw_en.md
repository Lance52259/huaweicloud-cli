# CreateCgw

This API is used to create a customer gateway to which a VPN gateway connects.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/customer-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --customer_gateway
    required    string    body    Specifies a customer gateway.
  --customer_gateway.id_value
    required    string    body    Specifies the identifier of a customer gateway.
  --customer_gateway.bgp_asn
    optional    integer    body    Specifies the BGP ASN of the gateway.
  --customer_gateway.ca_certificate
    optional    string    body    Specifies a CA Certificate.
  --customer_gateway.ca_certificate.content
    optional    string    body    Specifies the content in the CA certificate of the customer gateway
  --customer_gateway.ca_certificate.id
    optional    string    body    Specifies an existing certificate ID.
  --customer_gateway.id_type
    optional    string    body    Specifies the identifier type of a customer gateway.
  --customer_gateway.name
    optional    string    body    Specifies a gateway name.
  --customer_gateway.tags.[N].key
    optional    string    body    Specifies a tag key.
  --customer_gateway.tags.[N].value
    optional    string    body    Specifies a tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN CreateCgw --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN CreateCgw --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customer_gateway": {
      "bgp_asn": 0,
      "ca_certificate": {
        "content": "string",
        "id": "string"
      },
      "id_type": "ip",
      "id_value": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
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
hcloud VPN CreateCgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  customer_gateway
    string    Specifies a customer gateway.
  customer_gateway.id
    string    Specifies a gateway ID.
  customer_gateway.name
    string    Specifies a gateway name.
  customer_gateway.bgp_asn
    integer    Specifies the BGP ASN of the gateway.
  customer_gateway.id_type
    string    Specifies the identifier type of a customer gateway.
  customer_gateway.id_value
    string    Specifies the identifier of a customer gateway.
  customer_gateway.ca_certificate.id
    string    Specifies a certificate ID.
  customer_gateway.ca_certificate.serial_number
    string    Specifies the certificate serial number.
  customer_gateway.ca_certificate.signature_algorithm
    string    Specifies the signature algorithm.
  customer_gateway.ca_certificate.issuer
    string    Specifies the certificate issuer.
  customer_gateway.ca_certificate.subject
    string    Specifies the certificate subject.
  customer_gateway.ca_certificate.expire_time
    string    Specifies the time when the certificate expires.
  customer_gateway.ca_certificate.is_updatable
    boolean    Specifies whether the certificate content can be updated.
  customer_gateway.created_at
    string    Specifies the creation time.
  customer_gateway.updated_at
    string    Specifies the update time.
  customer_gateway.tags.[N].key
    string    Specifies a tag key.
  customer_gateway.tags.[N].value
    string    Specifies a tag value.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "customer_gateway": {
    "bgp_asn": 64512,
    "created_at": "2021-12-21T16:49:28.108+08:00",
    "id": "03c0aa3d-ebb0-4d5f-9be4-9d82473765d4",
    "id_type": "ip",
    "id_value": "10.12.13.21",
    "name": "stub-customer-gateway-id-1",
    "project_id": "065803628080d5e72fcac018766843e4",
    "updated_at": "2021-12-21T16:49:28.108+08:00"
  },
  "request_id": "285e43cb-0a96-4fe3-8b58-37f9b37fe59c"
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
