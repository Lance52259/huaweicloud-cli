# DeleteApplication

Deleting an application by application ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v1/applications/{{app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --app_id
    required    string    path    Application ID
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteApplication --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.id
    string    Application ID
  result.name
    string    Application Name
  result.region
    string    Region
  result.arrange_infos.[N].id
    string    task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "arrange_infos": [
      {
        "id": "5d55203938db46939cd41a66ef2c4a52"
      }
    ],
    "id": "20168cbc8504479d84f118ae72f87763",
    "name": "test_app",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
