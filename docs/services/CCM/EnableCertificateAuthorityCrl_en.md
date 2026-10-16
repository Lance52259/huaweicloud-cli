# EnableCertificateAuthorityCrl

This API is used to enable a CRL of the current CA.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificate-authorities/{{ca_id}}/crl/enable`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ca_id
    required    string    path    ID of the certificate for the CA you want to enable a CRL for.
  --obs_bucket_name
    required    string    body    OBS bucket name. 
    > - You must have created an agency and have PCA permissions on OBS granted to it. For details, see ** Certificate Revocation > Checking Permissions of an Agency ** and ** Certificate Revocation > Creating an Agency **.
    > - The specified OBS bucket must exist. Otherwise, an error will be reported.
  --valid_days
    required    integer    body    CRL update interval, in days.
  --crl_name
    optional    string    body    Name of the certificate revocation list. 
    > If you do not specify this parameter, the system uses the ID of the parent CA that issues the current certificate by default.
```

## Examples

1. Run `hcloud CCM EnableCertificateAuthorityCrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM EnableCertificateAuthorityCrl --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "crl_name": "value",
    "obs_bucket_name": "value",
    "valid_days": 1
  },
  "path": {
    "ca_id": "value"
  }
}
```

```bash
hcloud CCM EnableCertificateAuthorityCrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
