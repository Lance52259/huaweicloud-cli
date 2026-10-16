# ListTags

This API is used to query all tags of a tenant with a specified region and instance type.

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v1.0/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    query    Project ID
  --resource_types
    required    string    query    Resource type
  --tag_types
    required    string    query    Tag type
```

## Examples

```bash
hcloud TMS ListTags --cli-profile=profileName --project_id=value --resource_types=value --tag_types=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
  tags.[N].values.[N]
    array<string>    Tag value list.
  errors.[N].project_id
    string    Project ID.
  errors.[N].resource_type
    string    Resource type.
  errors.[N].error_code
    string    Error code.
  errors.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ],
  "tags": [
    {
      "key": "env",
      "values": [
        "test",
        "prod"
      ]
    },
    {
      "key": "flag",
      "values": [
        "0",
        "1"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
