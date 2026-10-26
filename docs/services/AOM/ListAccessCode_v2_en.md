# ListAccessCode

This API is used to obtain the credential for calling a Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/access-code`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AOM ListAccessCode/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_codes.[N].access_code
    string    Access code.
  access_codes.[N].access_code_id
    string    Access code ID.
  access_codes.[N].create_at
    integer    Creation time.
  access_codes.[N].status
    string    Status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_codes": [
    {
      "access_code": "b***OOJpV***B4ciU*******NfR2f9xZ******tgpba******yQS66Ih****a",
      "access_code_id": "c6*04****ee6e******092*****45**3",
      "create_at": 1700796457506243016,
      "status": "enable"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
