# ShowDedicatedHostTags

This API is used to query tags of a DeH. Tag Management Service (TMS) uses this API to query all tags of a DeH.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-host-tags/{{dedicated_host_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dedicated_host_id
    required    string    path    -
```

## Examples

```bash
hcloud DeH ShowDedicatedHostTags --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    -
  tags.[N].value
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key-test",
      "value": "value-test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
