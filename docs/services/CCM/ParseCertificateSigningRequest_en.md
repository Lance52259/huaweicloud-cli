# ParseCertificateSigningRequest

This API is used to parse a CSR.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates/csr/parse`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --csr
    required    string    body    Certificate signature request. Use **\r\n** or **\n** to replace the newline characters in the CSR. The replacement is not required if this API is requested through the console.
```

## Examples

```bash
hcloud CCM ParseCertificateSigningRequest --cli-profile=profileName --csr=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_algorithm
    string    Key algorithm.
  key_algorithm_length
    integer    Length of the key algorithm, in bits.
  signature_algorithm
    string    Signature algorithm with a specific signature and hash algorithm, for example, **SHA256withRSA**.
  public_key
    string    Public key content. 
    > The newline characters have been replaced with **\r\n**.
  distinguished_name.common_name
    string    Common certificate name (CN), the name can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  distinguished_name.country
    string    Country code, the value can contain only two characters.
  distinguished_name.state
    string    State or city name, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  distinguished_name.locality
    string    Country/Region, the value can contain a maximum of 128 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  distinguished_name.organization
    string    Organization name, the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
  distinguished_name.organizational_unit
    string    Organization Unit (OU), the value can contain a maximum of 64 characters, including "-", "_", ".", "*", " ", ",", letters, digits, and Chinese characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "distinguished_name": {
    "common_name": "test.com",
    "country": "CN",
    "locality": "chengdu",
    "organization": "HW",
    "organizational_unit": "IT",
    "state": "sichuan"
  },
  "key_algorithm": "RSA",
  "key_algorithm_length": 2048,
  "public_key": "-----BEGIN PUBLIC KEY-----\r\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAx1EX1JfOXquoFDjVi67T\r\npF4kFwetNnLwC0ZQtOK3fftX4/rkHwdGdsYAalzLz2ltlgbtLJHeKaNnjlqTL8bn\r\n0DVIxww6ZP6VaxpfKXaJ76GxDdvb5kp8yRFUAK8N2YQ0UIcsFoXn2CAx1dOtAaNF\r\nO+HwooRnp6GekZaRSYS2bk4olkQ83/2WkkTGC+tAmjSFG7AIY8jaO5RgX40YGANh\r\nU9UGOo8xCxux8k2dsXRnY+fxRiLWphiT2ij4CYURagETbKuRl9WOI+HFVkmIU/0p\r\n3FWqB0RdrRTEcAC+S5fmW75E85rAMh9f65wa/6eWcM6vlnby4Bbm1mcJdR3olgKJ\r\nUQIDAQAB\r\n-----END PUBLIC KEY-----\r\n",
  "signature_algorithm": "SHA256withRSA"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
