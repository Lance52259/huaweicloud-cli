# ListTags

This API is used to query tags of a resource. This API is a historical API. You are advised to use the APIs described in "Querying the Tags Added to a Cloud Connection" and "Querying the Tags of a Bandwidth Package".

- Service: CC (CC)
- API Version: v2
- Request: `GET /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type.
    
    - **cloud-connection**: cloud connection
    - **bandwidth-package**: bandwidth package
```

## Examples

```bash
hcloud CC ListTags/v2 --cli-profile=profileName --domain_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
