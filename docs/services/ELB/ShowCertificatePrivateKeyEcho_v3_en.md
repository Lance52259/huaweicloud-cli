# ShowCertificatePrivateKeyEcho

This API is used to query whether **private_key_echo** is set to **true** or **false**. This parameter defines whether to include **private_key** and **enc_private_key** in the response to each certificate API. If **private_key_echo** is set to **true**, the private key is returned. If set to **false**, the private key is anonymized as ****** and returned. The **private_key_echo** setting applies to the whole tenant project. It is enabled by default.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/certificates/settings/private-key-echo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ELB ShowCertificatePrivateKeyEcho/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  private_key_echo
    boolean    Specifies whether **private_key_echo** is enabled. 
    
    **Range**:
    + **true**: The private key is displayed in the responses of the APIs for querying, adding, and updating a certificate, as well as the API for querying the certificate list.
    + **false**: The private key is not displayed in the responses of all certificate APIs, but anonymized as *****.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "private_key_echo": true,
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
