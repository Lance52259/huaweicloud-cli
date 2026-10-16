# KeystoneListProjectsForUser

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list the projects accessible to a specified IAM user or used by an IAM user to list accessible projects.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/users/{{user_id}}/projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListProjectsForUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  projects.[N].is_domain
    boolean    false.
  projects.[N].description
    string    Description of the project.
  projects.[N].links.self
    string    Resource link.
  projects.[N].links.previous
    string    Previous resource link.
  projects.[N].links.next
    string    Next resource link.
  projects.[N].enabled
    boolean    Enabling status of the project.
  projects.[N].id
    string    Project ID.
  projects.[N].parent_id
    string    ID of the specified subproject.
    
     Or, account ID of a specified system project, for example, the cn-north-4 project.
  projects.[N].domain_id
    string    Account ID of the project.
  projects.[N].name
    string    Project name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/users/7116d09f88fa41908676fdd4b039e95b/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1cd8ea9800ff02f26c003d9336648",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/06f1cd8ea9800ff02f26c003d9336648"
      },
      "name": "cn-southwest-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "babf0605d15b4f9fbcacc6a8ee0f8d84",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/babf0605d15b4f9fbcacc6a8ee0f8d84"
      },
      "name": "MOS",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
