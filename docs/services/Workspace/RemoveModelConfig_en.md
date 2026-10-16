# RemoveModelConfig

Removes the association between model groups and resources (desktops or desktop tags) in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/ai-agents/model-configs/apply`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --items.[N].group_id
    required    string    body    Model group ID.
  --items.[N].resource_id
    required    string    body    Resource ID (agent instance ID or desktop tag in the **key:value** format).
  --items.[N].resource_type
    required    string    body    Resource type. The value can be **DESKTOP** (desktop instance) or **DESKTOP_TAG** (desktop tag).
```

## Examples

```bash
hcloud Workspace RemoveModelConfig --cli-profile=profileName --items.[N].group_id=value --items.[N].resource_id=value --items.[N].resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  deleted_count
    integer    Number of deleted items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].group_id
    string    Model group ID.
  failed_details.[N].resource_id
    string    Resource ID.
  failed_details.[N].reason
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deleted_count": 2,
  "failed_count": 0,
  "failed_details": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
