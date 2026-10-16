# ListCertificateAuthorityObsBucket

This API is used to query the list of OBS buckets. 
> This API can be used only when an agency is created. For details about how to create an agency, see **Certificate Revocation** > **Creating an Agency** in this document.

- Service: CCM (CCM)
- API Version: v1
- Request: `GET /v1/private-certificate-authorities/obs/buckets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCM ListCertificateAuthorityObsBucket --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of the OBS buckets.
  obs_buckets.[N].bucket_name
    string    Bucket name
  obs_buckets.[N].create_time
    integer    Creation time. The value is a timestamp in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "obs_buckets": [
    {
      "bucket_name": "admin1",
      "create_time": 1554867690718
    },
    {
      "bucket_name": "admin3",
      "create_time": 1554949519646
    }
  ],
  "total": 2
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
