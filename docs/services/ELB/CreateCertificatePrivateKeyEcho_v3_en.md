# CreateCertificatePrivateKeyEcho

This API is used to enable or disable **private_key_echo**. **private_key_echo** defines whether to include **private_key** and **enc_private_key** in the response to each certificate API. If **private_key_echo** is set to **true**, the private key is returned when APIs are called to create a certificate, update a certificate, query the certificate details, and query the certificate list. If **private_key_echo** is set to **false**, the private key is anonymized as ****** and returned. The **private_key_echo** setting applies to the whole tenant project. It is enabled by default.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/certificates/settings/private-key-echo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --private_key_echo
    required    boolean    body    **Definition**: Specifies whether to set **private_key_echo** to **true**.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: The private key is displayed in the responses of the APIs for querying, adding, and updating a certificate, as well as the API for querying the certificate list.
    - **false**: The private key is not displayed in the responses of all certificate APIs, but anonymized as *****.
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB CreateCertificatePrivateKeyEcho/v3 --cli-profile=profileName --project_id=value --private_key_echo=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  private_key_echo
    boolean    **Definition**: Specifies whether to set **private_key_echo** to **true**.
    
    **Range**:
    - **true**: The private key is displayed in the responses of the APIs for querying, adding, and updating a certificate, as well as the API for querying the certificate list.
    - **false**: The private key is not displayed in the responses of all certificate APIs, but anonymized as *****.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "private_key_echo": true,
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
