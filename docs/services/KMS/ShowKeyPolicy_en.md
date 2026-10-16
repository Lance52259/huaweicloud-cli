# ShowKeyPolicy

This API is used to query a key policy.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/key-policies/{{policy_id}}`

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
```

## Examples

```bash
hcloud KMS ShowKeyPolicy --cli-profile=profileName --project_id=value --policy_id=value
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
  policy_name
    string    **Definition**
    Key policy name
    **Range**
    N/A
  keyspace_id
    string    **Definition**
    Key space ID
    **Range**
    N/A
  policy.version
    string    **Definition**
    Key policy version
    **Range**
    N/A
  policy.validity_period.start_time
    string    **Definition**
    Effective time of a key policy
    **Range**
    N/A
  policy.validity_period.end_time
    string    **Definition**
    Key policy expiration time
    **Range**
    N/A
  policy.allowed_access_point.[N]
    array<string>    **Definition**
    Allowed access point ID list
    **Range**
    N/A
  policy.allowed_data_security_zone.[N]
    array<string>    **Definition**
    Allowed data security zone ID list
    **Range**
    N/A
  description
    string    **Definition**
    Key policy description
    **Range**
    N/A
  created_by
    string    **Definition**
    Key policy creator
    **Range**
    N/A
  create_time
    string    **Definition**
    Key policy creation time
    **Range**
    N/A
  last_modify_time
    string    **Definition**
    Last modification time of the key policy
    **Range**
    N/A
  last_access_time
    string    **Definition**
    Last access time of the key policy
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2026-06-02T02:39:08Z",
  "created_by": "0c4a17e3c0f6436f89340a8a985c644b",
  "description": "string",
  "keyspace_id": "string",
  "last_access_time": "string",
  "last_modify_time": "2026-06-02T02:39:08Z",
  "policy": "string",
  "policy_id": "84e49084-d68a-413b-ad5b-d191209d0fc0",
  "policy_name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
