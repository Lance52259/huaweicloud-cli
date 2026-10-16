# ListCgws

This API is used to query the customer gateway list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/customer-gateways`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cgw_id
    optional    string    query    CustomerGateway ID
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud VPN ListCgws --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  customer_gateways
    array    Specifies customer gateway information.
  customer_gateways.bgp_asn
    integer    Specifies the BGP ASN of the gateway.
  customer_gateways.ca_certificate
    string    -
  customer_gateways.ca_certificate.expire_time
    string    Specifies the time when the certificate expires.
  customer_gateways.ca_certificate.id
    string    Specifies a certificate ID.
  customer_gateways.ca_certificate.is_updatable
    boolean    Specifies whether the certificate content can be updated.
  customer_gateways.ca_certificate.issuer
    string    Specifies the certificate issuer.
  customer_gateways.ca_certificate.serial_number
    string    Specifies the certificate serial number.
  customer_gateways.ca_certificate.signature_algorithm
    string    Specifies the signature algorithm.
  customer_gateways.ca_certificate.subject
    string    Specifies the certificate subject.
  customer_gateways.created_at
    string    Specifies the creation time.
  customer_gateways.id
    string    Specifies a gateway ID.
  customer_gateways.id_type
    string    Specifies the identifier type of a customer gateway.
  customer_gateways.id_value
    string    Specifies the identifier of a customer gateway.
  customer_gateways.name
    string    Specifies a gateway name.
  customer_gateways.tags
    array    Specifies a tag.
  customer_gateways.tags.key
    string    Specifies a tag key.
  customer_gateways.tags.value
    string    Specifies a tag value.
  customer_gateways.updated_at
    string    Specifies the update time.
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Specifies the total number of customer gateways of the tenant.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "customer_gateways": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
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
