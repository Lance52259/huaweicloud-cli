# KeystoneCreateProject

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to create a project.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project.name
    required    string    body    Project name. The value must start with the ID of an existing region and can contain less than or equal to 64 characters. For example, the ID of the CN North-Beijing1 region is cn-north-1. You can create a subproject named cn-north-1_IAMProject in this region.
  --project.parent_id
    required    string    body    Project ID of the corresponding region. For example, the project ID of the CN North-Beijing1 region is 04dd42abe48026ad2fa3c01ad7fa...... For details about how to obtain a project ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --project.description
    optional    string    body    Project description, which can contain a maximum of 255 characters.
  --project.domain_id
    optional    string    body    Account ID of the project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneCreateProject/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneCreateProject/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project": {
      "description": "IAMDescription",
      "domain_id": "d1294857fdf64251994892b344f53e88",
      "name": "cn-north-1_IAMProject",
      "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneCreateProject/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  project.is_domain
    boolean    false.
  project.description
    string    Description of the project.
  project.links.self
    string    Resource link.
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

### Successful response example (HTTP 201)

```json
{
  "project": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/projects/07707ab14980265e2f5fc003a021bbc3"
    },
    "name": "cn-north-1_IAMProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
