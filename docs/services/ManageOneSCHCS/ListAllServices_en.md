# ListAllServices

Querying services

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/services?page=1&size=10"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page
    optional    integer    query    Indicates the number of pages during pagination query, the parameter range is 1-999.
  --size
    optional    integer    query    Indicates the maximum number of records displayed per page during pagination query.0-99,If this parameter is set to 0, full data is queried by default
```

## Examples

```bash
hcloud ManageOneSCHCS ListAllServices --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "connect_timeout": 0,
      "context_path": "/kkk",
      "create_time": 1548372697015,
      "host": null,
      "id": "43728bfa-8588-4598-90fa-f2e1b794c1d7",
      "name": "ooo1",
      "path": null,
      "port": 0,
      "protocol": null,
      "read_timeout": 0,
      "retries": 0,
      "update_time": 1548372697015,
      "write_timeout": 0
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
