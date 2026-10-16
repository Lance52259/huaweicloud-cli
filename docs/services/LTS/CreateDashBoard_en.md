# CreateDashBoard

Creating a Dashboard

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/dashboard`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --title
    required    string    body    Dashboard Name
  --group_name
    optional    string    body    Dashboard Group Name
```

## Examples

```bash
hcloud LTS CreateDashBoard --cli-profile=profileName --project_id=value --title=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "charts": [],
  "filters": [],
  "group_name": "",
  "id": "2bf23310-83c2-4962-898f-79ebd057a256",
  "last_update_time": 1669637866189,
  "project_id": "2a473356cca5487f8373be891bffc1cf",
  "title": "test",
  "useSystemTemplate": false
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0736",
    "details": "The number of log dashboards exceeds the maximum"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
