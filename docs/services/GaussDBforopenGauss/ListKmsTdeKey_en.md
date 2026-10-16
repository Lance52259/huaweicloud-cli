# ListKmsTdeKey

This API is used to query keys.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/kms/list-keys/{{kms_project_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --kms_project_name
    required    string    path    **Definition**:
    Name of a resource space, where you can view the ID of the KMS master key used by GaussDB for transparent data encryption.  To obtain the value, see [Obtaining a Project ID](#EN-US_TOPIC_0000001977546678).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ListKmsTdeKey --cli-profile=profileName --project_id=value --kms_project_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_details.[N].key_id
    string    **Definition**:
    Key ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_details.[N].default_key_flag
    string    **Definition**:
    Default master key flag.
    **Constraints**:
    N/A
    **Range**:
    1: default master key.  0: non-default master key.
    **Default Value**:
    N/A
  key_details.[N].key_alias
    string    **Definition**:
    Key alias.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_details.[N].key_spec
    string    **Definition**:
    Key generation algorithm.
    **Constraints**:
    N/A
    **Range**:
    AES_256: 256-bit AES symmetric cryptographic algorithm.  SM4: 128-bit SM series symmetric cryptographic algorithm.  RSA_2048: 2048-bit RSA asymmetric cryptographic algorithm.  RSA_3072: 3072-bit RSA asymmetric cryptographic algorithm.  RSA_4096: 4096-bit RSA asymmetric cryptographic algorithm.  EC_P256: 256-bit elliptic curve (NIST P-256) asymmetric cryptographic algorithm.  EC_P384: 384-bit elliptic curve (NIST P-384) asymmetric cryptographic algorithm.  SM2: SM series elliptic curve asymmetric cryptographic algorithm.  ALL: All algorithms are supported.
    **Default Value**:
    N/A
  key_details.[N].domain_id
    string    **Definition**:
    User domain ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_details.[N].key_state
    string    **Definition**:
    Key status.
    **Constraints**:
    N/A
    **Range**:
    1: to be activated  2: enabled  3: disabled  4: pending deletion  5: pending import
    **Default Value**:
    N/A
  authorized_id
    string    **Definition**:
    Authorized user ID. This must be set for the current user when enabling transparent data encryption.  For details, see the API [Creating a Grant](https://support.huaweicloud.com/intl/en-us/api-dew/CreateGrant.html).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  authorized_name
    string    **Definition**:
    Authorized username.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorized_id": "6a4ace47839542ff841520769123131",
  "authorized_name": "default_kms_user",
  "key_details": [
    {
      "default_key_flag": "0",
      "domain_id": "0611e0475e00d5d10fabc017d8af04a0",
      "key_alias": "KMS-hwx627992",
      "key_id": "1df79795-a726-460a-baed-2585309b7566",
      "key_spec": "AES_256",
      "key_state": "2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
