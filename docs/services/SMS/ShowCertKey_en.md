# ShowCertKey

If the block-level migration method is used, the Agent installed on the source server communicates with the target server through an SSL socket. This API is used to download the certificate and private key (in PEM format) required for data migration.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks/{{task_id}}/certkey`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --enable_ca_cert
    optional    boolean    query    This API is used to indicate whether to generate a CA certificate.
```

## Examples

```bash
hcloud SMS ShowCertKey --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cert
    string    The source certificate.
  private_key
    string    The source private key.
  ca
    string    The CA certificate.
  target_mgmt_cert
    string    The certificate of the target server for migration task management.
  target_mgmt_private_key
    string    The private key of the target server for migration task management.
  target_data_cert
    string    The certificate of the target server for data migration.
  target_data_private_key
    string    The private key of the target server for data migration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ca": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----",
  "cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----",
  "target_data_cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----",
  "target_data_private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----",
  "target_mgmt_cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----",
  "target_mgmt_private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
