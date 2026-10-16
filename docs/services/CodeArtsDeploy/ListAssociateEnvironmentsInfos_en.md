# ListAssociateEnvironmentsInfos

This API is used to query information about the environment associated with a host cluster.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/resources/host-groups/{{group_id}}/environments/infos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --page_index
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records per page
```

## Examples

```bash
hcloud CodeArtsDeploy ListAssociateEnvironmentsInfos --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  total
    integer    Total number of associated environments
  result.[N].id
    string    Environment ID
  result.[N].name
    string    Environment name
  result.[N].app_id
    string    Application ID
  result.[N].app_name
    string    Application name
  result.[N].project_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "app_id": "8ddf0566c1784da29faac80516fa8425",
      "app_name": "TestApp",
      "id": "54e5b8b0d10148cc96142ac9d6c1c1f6",
      "name": "TestEnvironment",
      "project_id": "7e6caf3cd9a64d5b8ea451e38221892e"
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
