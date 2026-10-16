# ShowIpGroupRelatedListeners

This API is used to query the listeners associated with an IP address group.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}/related-listeners`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ipgroup_id
    required    string    path    **Definition**: Specifies the ID of an IP address group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowIpGroupRelatedListeners/v3 --cli-profile=profileName --project_id=value --ipgroup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "listeners": [
    {
      "id": "10000000-0000-0000-0000-000000000001"
    },
    {
      "id": "10000000-0000-0000-0000-000000000002"
    },
    {
      "id": "10000000-0000-0000-0000-000000000003"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
