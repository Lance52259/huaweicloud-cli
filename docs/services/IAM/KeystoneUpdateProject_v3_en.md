# KeystoneUpdateProject

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify project information.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PATCH /v3/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --project.description
    optional    string    body    Project description, which can contain a maximum of 255 characters. Either name or description must be specified.
  --project.name
    optional    string    body    Project name, which must start with the ID of an existing region and can contain less than or equal to 64 characters. The region to which the project belongs cannot be changed. For example, if the original project name is cn-north-1_IAMProject, the new project name must also start with cn-north-1_. Either name or description must be specified.
```

## Examples

```bash
hcloud IAM KeystoneUpdateProject/v3 --cli-profile=profileName --project_id=value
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
  project.extra
    object    Additional information about the project.
  project.links.self
    string    Resource link.
  project.enabled
    boolean    Enabling status of the project.
  project.id
    string    Project ID.
  project.parent_id
    string    Project ID of the corresponding region. For example, the project ID of the CN North-Beijing1 region is 04dd42abe48026ad2fa3c01ad7fa......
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
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "extra": {},
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/projects/07707ab14980265e2f5fc003a021bbc3"
    },
    "name": "cn-north-1_IAMNewProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
