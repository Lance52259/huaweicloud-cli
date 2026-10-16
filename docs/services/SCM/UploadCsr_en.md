# UploadCsr

Upload CSR

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/csr/upload`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --csr
    required    string    body    Certificate CSR file
  --name
    required    string    body    User-defined CSR name.
  --private_key
    optional    string    body    Certificate private key file
```

## Examples

```bash
hcloud SCM UploadCsr --cli-profile=profileName --csr=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    CSR ID.
  name
    string    User-defined CSR name.
  create_time
    integer    CSR creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1685325399000,
  "id": "474a519e2c884c34a2d01033a6493b3c",
  "name": "xxxx"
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
