# ListApp

This API is used to query apps.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of apps to list in a single API call
  --start_app_name
    optional    string    query    Name of the app to start the list with. The returned app list does not contain this app name.
  --stream_name
    optional    string    query    Name of the stream whose apps will be returned
```

## Examples

```bash
hcloud DIS ListApp --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  has_more_app
    boolean    Whether there are more matching consumer applications.
    
    - **true**: yes
    - **false**: no
  apps.[N].app_name
    string    Name of the app
  apps.[N].app_id
    string    Unique identifier of the app
  apps.[N].create_time
    integer    Time when the app is created, in milliseconds
  apps.[N].commit_checkpoint_stream_names.[N]
    array<string>    List of associated streams
  total_number
    integer    Total number of apps that meet criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
    {
      "app_id": "bd6IPpvgiIflQPMpi9M",
      "app_name": "newstream",
      "create_time": 1593569685875
    }
  ],
  "has_more_app": true,
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
