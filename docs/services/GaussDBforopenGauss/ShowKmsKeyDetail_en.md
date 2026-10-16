# ShowKmsKeyDetail

This API is used to query details about a KMS key.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/kms/{{kms_key_id}}/describe-key/{{kms_project_name}}`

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
  --kms_key_id
    required    string    path    **Definition**:
    KMS key ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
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
hcloud GaussDBforopenGauss ShowKmsKeyDetail --cli-profile=profileName --project_id=value --kms_key_id=value --kms_project_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    **Definition**:
    Key ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_alias
    string    **Definition**:
    Key alias.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  domain_id
    string    **Definition**:
    User domain ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  key_state
    string    **Definition**:
    Key status.
    **Constraints**:
    N/A
    **Range**:
    1: to be activated  2: enabled  3: disabled  4: pending deletion  5: pending import
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "5cf7b58fe8f14bacaa1abe2ec01feb5f",
  "key_alias": "KMS-gaussdb-te",
  "key_id": "48891736-c787-4f17-8f6c-9e227e9ca4c7",
  "key_state": "2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
