# UpdateKeyPolicy

This API is used to update a key policy.

- Service: KMS (KMS)
- API Version: v2
- Request: `PUT /v1.0/{{project_id}}/kms/key-policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Key policy ID
    **Constraints**
    N/A
    **Range**
    The value must be in UUID format consisting of 36 characters.
    **Default Value**
    N/A
  --policy
    required    string    body    **Definition**
    Modified key policy
    **Constraints**
    The value must be a converted JSON string.
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Key policy description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS UpdateKeyPolicy --cli-profile=profileName --project_id=value --policy_id=value --policy=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    **Definition**
    Key policy ID
    **Range**
    N/A
  policy.version
    string    Key policy version
  policy.validity_period.start_time
    string    Effective time of a key policy
  policy.validity_period.end_time
    string    Key policy expiration time
  policy.allowed_access_point.[N]
    array<string>    Allowed access point ID list
  policy.allowed_data_security_zone.[N]
    array<string>    Allowed data security zone ID list
  description
    string    **Definition**
    Key policy description
    **Range**
    N/A
  last_modify_time
    string    **Definition**
    Last update time of the key policy
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "string",
  "last_modify_time": "string",
  "policy": "string",
  "policy_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
