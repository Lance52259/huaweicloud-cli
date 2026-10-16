# ListGcnTenantTags

This API is used to query all central network tags in an account.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/gcn/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    string    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --offset
    optional    string    query    Offset. The query starts from the next piece of data indexed by this parameter. This parameter is not required when you query the resources on the first page. The value in the response returned for querying the resources on the previous page will be included in this parameter for querying the resources on subsequent pages. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a positive integer, and the default value is **0**.
```

## Examples

```bash
hcloud CC ListGcnTenantTags/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags
    array    All tags.
  tags.key
    string    -
  tags.values
    array    List of values with the same key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key",
      "values": [
        "value"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
