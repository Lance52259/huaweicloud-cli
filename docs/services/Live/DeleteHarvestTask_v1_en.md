# DeleteHarvestTask

Delete a Live2VOD Task

- Service: Live (Live)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/ott/harvest/task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --job_id
    required    string    query    Task ID
```

## Examples

```bash
hcloud Live DeleteHarvestTask/v1 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "OttHarvestJob_1716336706_1716340306_0acdsds"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists",
  "job_id": "OttHarvestJob_1716336706_1716340306_0acdsds"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
