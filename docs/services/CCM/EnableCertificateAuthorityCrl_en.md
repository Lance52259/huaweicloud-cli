# EnableCertificateAuthorityCrl

This API is used to enable a CRL of the current CA.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificate-authorities/{{ca_id}}/crl/enable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM EnableCertificateAuthorityCrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM EnableCertificateAuthorityCrl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "crl_name": "string",
    "obs_bucket_name": "pca-crl-1",
    "valid_days": 7
  },
  "path": {
    "ca_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM EnableCertificateAuthorityCrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
