# ListResourcesTags

Querying Tags of a Specified Resource Type

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Resource type
  --limit
    optional    integer    query    Query record count.
  --offset
    optional    integer    query    Index position offset.
```

## Examples

```bash
hcloud DLI ListResourcesTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    tags count。
  tags
    array    List of tags
  tags.key
    string    Key
  tags.values
    array    Values
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
