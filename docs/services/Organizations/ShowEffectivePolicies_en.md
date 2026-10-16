# ShowEffectivePolicies

This API is used to query the effective policy of a specific type for the specified account. This API cannot be used to query the information about service control policies. This API can be called only from the organization's management account or a delegated administrator account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/entities/effective-policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --entity_id
    required    string    query    Unique ID of an account. Currently, the effective policy of the root and organizational units cannot be queried.
  --policy_type
    required    string    query    Name of a policy type. Currently, the value tag_policy is available.
```

## Examples

```bash
hcloud Organizations ShowEffectivePolicies --cli-profile=profileName --entity_id=value --policy_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entity_id": "c2acfcdf5fc7461a88f20094963e56c8",
  "last_updated_at": "2023-01-11T11:00:00Z",
  "policy_content": "{\"tags\":{\"color\":{\"tag_value\":[],\"tag_key\":\"Color\",\"enforced_for\":[\"iam:policy\"]},\"key_string\":{\"tag_value\":[\"AA\",\"BB\",\"cc\"],\"tag_key\":\"key_String\",\"enforced_for\":[\"iam:policy\"]},\"project\":{\"tag_value\":[\"Maintenance\",\"Escalations\"],\"tag_key\":\"Project\"}}}",
  "policy_type": "tag_policy"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
