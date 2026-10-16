# KeystoneShowProject

This API is used to query the detailed information about a project based on the project ID.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/projects/{{project_id}}`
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
hcloud IAM KeystoneShowProject/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project.is_domain
    boolean    false.
  project.description
    string    Description of the project.
  project.links.self
    string    Resource link.
  project.links.previous
    string    Previous resource link.
  project.links.next
    string    Next resource link.
  project.enabled
    boolean    Enabling status of the project.
  project.id
    string    Project ID.
  project.parent_id
    string    ID of the specified subproject.
    
     Or, account ID of a specified system project, for example, the cn-north-4 project.
  project.domain_id
    string    Account ID of the project.
  project.name
    string    Project name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "description": "",
    "domain_id": "44c0781c83484eb9a4a5d4d233522cea",
    "enabled": true,
    "id": "2e93d63d8d2249f5a4ac5e2c78586a6e",
    "is_domain": false,
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.myhuaweicloud.com/v3/projects/2e93d63d8d2249f5a4ac5e2c78586a6e"
    },
    "name": "MOS",
    "parent_id": "44c0781c83484eb9a4a5d4d233522cea"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
