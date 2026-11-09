# UpdateCgw

This API is used to update a customer gateway with a specified gateway ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/customer-gateways/{{customer_gateway_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --customer_gateway_id
    required    string    path    Specifies a customer gateway ID.
  --customer_gateway
    required    string    body    Specifies a customer gateway.
  --customer_gateway.ca_certificate
    optional    string    body    Specifies a CA Certificate.
  --customer_gateway.ca_certificate.content
    optional    string    body    Specifies the content in the CA certificate of the customer gateway
  --customer_gateway.ca_certificate.id
    optional    string    body    Specifies an existing certificate ID.
  --customer_gateway.name
    optional    string    body    Specifies a gateway name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateCgw --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateCgw --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customer_gateway": {
      "ca_certificate": {
        "content": "string",
        "id": "string"
      },
      "name": "string"
    }
  },
  "path": {
    "customer_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateCgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "customer_gateway": {
    "bgp_asn": 0,
    "ca_certificate": {
      "expire_time": "string",
      "id": "string",
      "is_updatable": true,
      "issuer": "string",
      "serial_number": "string",
      "signature_algorithm": "string",
      "subject": "string"
    },
    "created_at": "string",
    "id": "string",
    "id_type": "string",
    "id_value": "string",
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "string"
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
