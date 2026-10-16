# ListSummary



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/transcodings/summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --range
    required    string    query    -
```

## Examples

```bash
hcloud MPC ListSummary --cli-profile=profileName --project_id=value --range=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  summary.[N].duration
    number    -
  summary.[N].task_count
    integer    -
  summary.[N].date
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "summary": [
    {
      "date": "string",
      "duration": 0,
      "task_count": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
