# ListScriptResourceTags

Querying the Resource Tag List.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/script/{{resource_type}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    path    Resource type:
    - coc:script
  --limit
    optional    string    query    Maximum number of queries.
  --offset
    optional    string    query    Indicates the start position of the query.
```

## Examples

```bash
hcloud COC ListScriptResourceTags --cli-profile=profileName --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.tags.[N].key
    string    Indicates the key of the tag.
  data.tags.[N].values.[N]
    array<string>    All values corresponding to the key of the tag.
  data.total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "tags": [
      {
        "key": "22",
        "values": [
          "33"
        ]
      },
      {
        "key": "11",
        "values": [
          "2"
        ]
      }
    ],
    "total": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
