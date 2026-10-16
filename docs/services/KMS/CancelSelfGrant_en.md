# CancelSelfGrant

- Description: This API is used to retire a grant. After a grant is retired, the grantee no longer has the permission to perform operations on the granted key.
  For example, user A grants user B the permission to operate on key A, and grants user C the permission to revoke the grant.
  In this case, users A, B, and C can all retire the grant. After the grant is retired, user B can no longer use the key A.
- Note:
     The following users can retire a grant:
   - User who created the grant.
   - Users specified by **retiring_principal**.
   - Users specified by **grantee_principal** in a grant list that contains **retire-grant**.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/retire-grant`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --grant_id
    required    string    body    Grant ID, which contains 64 bytes and matches the regular expression **^[A-Fa-f0-9]{64}$**.
             Example: 7c9a3286af4fcca5f0a385ad13e1d21a50e27b6dbcab50f37f30f93b8939827d
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --sequence
    optional    string    body    36-byte sequence number of a request message. Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

```bash
hcloud KMS CancelSelfGrant --cli-profile=profileName --project_id=value --grant_id=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
