# KeystoneListFederationProjects

This API is used to list the projects in which resources are accessible to federated users.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

 >- The API [Listing Projects Accessible to an IAM User](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=KeystoneListAccessibleProjectsToUser) is recommended because it can return the same response.

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneListFederationProjects/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  projects.[N].is_domain
    boolean    false.
  projects.[N].description
    string    Description of the project.
  projects.[N].links.self
    string    Resource link.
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
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1cbbaf280106b2f14c00313a9d065",
      "is_domain": false,
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/projects/06f1cbbaf280106b2f14c00313a9d065"
      },
      "name": "af-south-1",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "065a7c66da0010992ff7c0031e5a5e7d",
      "is_domain": false,
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/projects/065a7c66da0010992ff7c0031e5a5e7d"
      },
      "name": "cn-east-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
