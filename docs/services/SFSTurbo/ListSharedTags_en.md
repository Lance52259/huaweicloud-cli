# ListSharedTags

This API is used to query the tags of all file systems of a tenant.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned tags
  --offset
    optional    integer    query    Tag query offset
```

## Examples

```bash
hcloud SFSTurbo ListSharedTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
    
    A key can contain a maximum of 128 characters and cannot be left blank.
  tags.[N].values.[N]
    array<string>    Tag values. Each value can contain a maximum of 255 characters. An empty list of values can match with any value. All values of a tag key are in the OR relationship.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        ""
      ]
    },
    {
      "key": "key2",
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
