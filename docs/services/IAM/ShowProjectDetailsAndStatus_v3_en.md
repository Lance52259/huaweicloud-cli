# ShowProjectDetailsAndStatus

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query project details and status.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3-ext/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud IAM ShowProjectDetailsAndStatus/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project.domain_id
    string    Account ID of the project.
  project.is_domain
    boolean    false.
  project.parent_id
    string    ID of the specified subproject.
    
     Or, account ID of a specified system project, for example, the cn-north-4 project.
  project.name
    string    Project name.
  project.description
    string    Description of the project.
  project.id
    string    Project ID.
  project.enabled
    boolean    Enabling status of the project.
  project.status
    string    Project status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "name": "cn-north-1_IAMProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878",
    "status": "normal"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
