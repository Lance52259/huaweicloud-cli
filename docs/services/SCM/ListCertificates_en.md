# ListCertificates

This API is used to query the certificate list by certificate name or bound domain name.

- Service: SCM (SCM)
- API Version: v3
- Request: `GET /v3/scm/certificates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --content
    optional    string    query    Keyword for fuzzy search by certificate name or domain
  --deploy_support
    optional    boolean    query    Whether to filter only certificates that can be deployed.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter. If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for. In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - The value is **all**.
    - The value is **0**.
    - The value matches the **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$** regular expression.
  --expired_days_since
    optional    integer    query    The certificate is within the validity period or expires in a maximum of xx days.
  --limit
    optional    integer    query    Number of certificate records on each page. The options are as follows:
    - **10**: 10 certificate records can be displayed on each page.
    - **20**: 20 certificate records can be displayed on each page.
    - **50**: 50 certificate records can be displayed on each page.
  --offset
    optional    integer    query    Query offset.
  --owned_by_self
    optional    boolean    query    Whether the resource belongs to the current tenant. The options are as follows:
    - true: Only resources that belong to the current tenant are queried, excluding shared resources.
    - false: Query the current tenant and the resources shared with the tenant.
  --sort_dir
    optional    string    query    Sorting order. The returned certificates are listed by parameter **sort_key**. The options are as follows:
    - **ASC**: ascending order
    - **DESC**: descending order
  --sort_key
    optional    string    query    Sorting criteria. The options are as follows:
    - certExpiredTime: Certificate expiration time.
    - **certStatus**: certificate status
    - **certUpdateTime**: Certificate update time.
  --status
    optional    string    query    Certificate status. The options are as follows:
    -**ALL**: All certificate statuses.
    - **PAID**: The certificate has been paid and needs to be applied for from the CA.
    - **ISSUED**: The certificate has been issued.
    - **CHECKING**: The certificate application is being reviewed.
    - **CANCELCHECKING**: The certificate application cancellation is being reviewed.
    - **UNPASSED**: The certificate application fails.
    - **EXPIRED**: The certificate has expired.
    - **REVOKING**: The certificate revocation application is being reviewed.
    - **REVOKED**: The certificate has been revoked.
    - **UPLOAD**: The certificate is being managed.
    - **CHECKING_ORG**: The organization verification is to be completed.
    - **ISSUING**: The certificate is to be issued.
    - **SUPPLEMENTCHECKING**: Additional domain names to be added for a multi-domain certificate are being reviewed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM ListCertificates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ListCertificates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "content": "value",
    "deploy_support": true,
    "enterprise_project_id": "value",
    "expired_days_since": 1,
    "limit": 1,
    "offset": 1,
    "owned_by_self": true,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificates.[N].id
    string    Certificate ID.
  certificates.[N].name
    string    Certificate name.
  certificates.[N].domain
    string    Domain name bound to a certificate.
  certificates.[N].sans
    string    Additional domain name bound to a multi-domain certificate.
  certificates.[N].signature_algorithm
    string    Signature algorithm.
  certificates.[N].deploy_support
    boolean    Whether deployment is supported.
  certificates.[N].type
    string    Certificate type. The options are:
    **DV_SSL_CERT**, **DV_SSL_CERT_BASIC**, **EV_SSL_CERT**,
    **EV_SSL_CERT_PRO**, **OV_SSL_CERT**, or **OV_SSL_CERT_PRO**
  certificates.[N].brand
    string    Certificate authority. The value can be GLOBALSIGN, SYMANTEC, GEOTRUST or CFCA.
  certificates.[N].expire_time
    string    Certificate expiration time.
  certificates.[N].domain_type
    string    Zone type. The options are:
    - **SINGLE_DOMAIN**: Single domain names
    - **WILDCARD**: Wildcard domain names
    - **MULTI_DOMAIN**: Multiple domain names
  certificates.[N].validity_period
    integer    Certificate validity period, in months. [CCM provides a solution for purchasing certificates with a multi-year validity period. This multi-year certificate takes effect by adding multiple SSL certificates with a validity period of one year. For example, a certificate with three years' validity period contains three SSL certificates with one-year validity period and the same specifications. The system automatically applies for a second certificate based on the information about the first certificate 30 days before the first certificate expires.] (tag:hws)
  certificates.[N].status
    string    Certificate status. The options are as follows:
    - **PAID**: The certificate has been paid and needs to be applied for from the CA.
    - **ISSUED**: The certificate has been issued.
    - **CHECKING**: The certificate application is being reviewed.
    - **CANCELCHECKING**: The certificate application cancellation is being reviewed.
    - **UNPASSED**: The certificate application fails.
    - **EXPIRED**: The certificate has expired.
    - **REVOKING**: The certificate revocation application is being reviewed.
    - **CANCLEREVOKING**: The cancellation on certificate revocation is being reviewed.
    - **REVOKED**: The certificate has been revoked.
    - **UPLOAD**: The certificate is being managed.
    - **SUPPLEMENTCHECKING**: Additional domain names to be added for a multi-domain certificate are being reviewed.
    - **CANCELSUPPLEMENTING**: The cancellation on additional domain names to be added is being reviewed.
  certificates.[N].domain_count
    integer    Number of domain names can be bound to a certificate.
  certificates.[N].wildcard_count
    integer    Number of wildcard domain names can be bound to a certificate.
  certificates.[N].description
    string    Certificate description
  certificates.[N].domain_id
    string    Account ID.
  certificates.[N].enterprise_project_id
    string    Enterprise project ID. The default value is **0**.
    For users who have enabled the enterprise project function, this value indicates that resources are in the default enterprise project.
    For users who have not enabled the enterprise project function, this value indicates that resources are not in the default enterprise project.
  total_count
    integer    Number of certificates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "brand": "GEOTRUST",
      "deploy_support": true,
      "description": null,
      "domain": "www.zx.com",
      "domain_count": 2,
      "domain_type": "MULTI_DOMAIN",
      "expire_time": "2021-05-27 16:46:25.0",
      "id": "scs1554192131150",
      "name": "test",
      "sans": "a.zx.com;b.zx.com",
      "signature_algorithm": "SHA256WITHRSA",
      "status": "ISSUED",
      "type": "OV_SSL_CERT",
      "validity_period": 12,
      "wildcard_count": 0
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
