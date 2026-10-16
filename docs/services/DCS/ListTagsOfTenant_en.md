# ListTagsOfTenant

This API is used to query the tags of all resources owned by a tenant in a specific project.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dcs/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DCS ListTagsOfTenant --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key, which can contain a maximum of 36 Unicode characters.
  tags.[N].values.[N]
    array<string>    Tag value.
     - Each value can contain a maximum of 43 Unicode characters.
     - The value can be an empty character string.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": 1,
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": 2,
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
