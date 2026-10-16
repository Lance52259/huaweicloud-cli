# BatchDeleteCertificates

This API is used to batch delete certificates.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/certificates/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --certificates.[N]
    optional    array<string>    body    Specifies the IDs of the certificates to be deleted.
```

## Examples

1. Run `hcloud ELB BatchDeleteCertificates/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeleteCertificates/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificates": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchDeleteCertificates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID. 
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  certificates.[N].id
    string    Specifies the IDs of the certificates.
  certificates.[N].ret_status
    string    Specifies the deletion result of a certificate. **not found** indicates that the certificate does not exist, and **successful** indicates that the certificate is deleted.
  certificates.[N].ret_code
    string    Specifies the error code when the deletion fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_status": "successful"
    },
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_status": "successful"
    }
  ],
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
