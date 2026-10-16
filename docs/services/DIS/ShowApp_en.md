# ShowApp

This API is used to query app details.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apps/{{app_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    path    Name of the app to be queried
```

## Examples

```bash
hcloud DIS ShowApp --cli-profile=profileName --project_id=value --app_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_name
    string    Name of the app
  app_id
    string    Unique identifier of the app
  create_time
    integer    Time when the app is created, in milliseconds
  commit_checkpoint_stream_names.[N]
    array<string>    List of associated streams
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "bd6IPpvgiIflQPMpi9M",
  "app_name": "newstream",
  "commit_checkpoint_stream_names": [
    "newstream"
  ],
  "create_time": 1593569685875
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
