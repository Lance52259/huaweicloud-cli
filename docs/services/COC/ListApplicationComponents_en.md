# ListApplicationComponents

Query Component.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/components`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    Maximum number of returns.
  --application_id
    optional    string    query    Application ID.
  --marker
    optional    string    query    Pagination parameter, the last ID of the previous page request.
```

## Examples

```bash
hcloud COC ListApplicationComponents --cli-profile=profileName --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    UUID assigned by CMDB.
  data.[N].name
    string    Name.
  data.[N].code
    string    code。
  data.[N].domain_id
    string    Domain ID.
  data.[N].application_id
    string    Application ID.
  data.[N].ep_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "application_id": "string",
      "code": "string",
      "domain_id": "string",
      "ep_id": "string",
      "id": "string",
      "name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
