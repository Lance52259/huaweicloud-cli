# KeystoneListProjects

This API is used to query project information.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    optional    string    query    Account ID of the target project. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --enabled
    optional    boolean    query    Enabling status of the project.
  --is_domain
    optional    boolean    query    Leave this field blank.
  --name
    optional    string    query    Project name. For details about how to obtain the project name, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --page
    optional    integer    query    Page number for pagination query. The minimum value is 1. This parameter must be used together with per_page.
  --parent_id
    optional    string    query    Specify the ID of a subproject.
    
     Alternatively, specify the account ID of a system project, for example, the cn-north-4 project.
    
    
     For details about how to obtain the project ID and account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --per_page
    optional    integer    query    Number of data records to be displayed on each page. The value ranges from 1 to 5000. This parameter must be used together with page.
```

## Examples

1. Run `hcloud IAM KeystoneListProjects/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneListProjects/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_id": "value",
    "enabled": true,
    "is_domain": true,
    "name": "value",
    "page": 1,
    "parent_id": "value",
    "per_page": 1
  }
}
```

```bash
hcloud IAM KeystoneListProjects/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "self": "https://iam.huaweicloud.com/v3/projects"
  },
  "projects": [
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "06f1c15e6f0010672f86c003006c5f17",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/06f1c15e6f0010672f86c003006c5f17"
      },
      "name": "ap-southeast-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    },
    {
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "065a7c66da0010992ff7c0031e5a5e7d",
      "is_domain": false,
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/projects/065a7c66da0010992ff7c0031e5a5e7d"
      },
      "name": "cn-east-2",
      "parent_id": "d78cbac186b744899480f25bd022f468"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
