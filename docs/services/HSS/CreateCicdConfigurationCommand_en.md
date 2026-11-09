# CreateCicdConfigurationCommand

This API is used to generate a CI/CD access configuration command.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/cicd/configurations/create-command`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --cicd_id
    required    string    body    **Definition**
    CI/CD identifier.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --iac_scan_info.configuration_mode
    optional    string    body    **Definition**
    Configuration method.
    **Constraints**
    N/A
    **Range**
    - **local_directory**: local directory
    - **remote_address**: HTTPS remote address
    - **git_repository_address**: Git repository address
    
    **Default Value**
    N/A
  --iac_scan_info.path
    optional    string    body    **Definition**
    Configuration file path.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --image_name
    optional    string    body    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.image_name
    optional    string    body    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.image_version
    optional    string    body    **Definition**
    Image tag.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.is_blocking
    optional    boolean    body    **Definition**
    Whether the pipeline blocks risks.
    **Constraints**
    N/A
    **Range**
    - **true**: The pipeline is blocked.
    - **false**: The pipeline is not blocked.
    
    **Default Value**
    N/A
  --image_scan_info.login_password
    optional    string    body    **Definition**
    Password of an image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.login_user_name
    optional    string    body    **Definition**
    Username for logging in to the image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.namespace
    optional    string    body    **Definition**
    Organization name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.pipeline_type
    optional    string    body    **Definition**
    Pipeline type.
    **Constraints**
    N/A
    **Range**
    - **jenkins**: Jenkins pipeline
    - **codearts**: CodeArts pipeline
    
    **Default Value**
    N/A
  --image_scan_info.repository_address
    optional    string    body    **Definition**
    Image repository address.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --image_scan_info.scan_type
    optional    string    body    **Definition**
    Scan scope.
    **Constraints**
    N/A
    **Range**
    - **local_image**: Local image. This is an image scan parameter.
    - **remote_image**: Remote image repository. This is an image scan parameter.
    
    **Default Value**
    N/A
  --image_version
    optional    string    body    **Definition**
    Image tag.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --is_blocking
    optional    boolean    body    **Definition**
    Whether the pipeline blocks risks.
    **Constraints**
    N/A
    **Range**
    - **true**: The pipeline is blocked.
    - **false**: The pipeline is not blocked.
    
    **Default Value**
    N/A
  --is_iac_scan
    optional    boolean    body    **Definition**
    Whether to scan IaC.
    **Constraints**
    N/A
    **Range**
    - **true**: Scan.
    - **false**: Do not scan.
    
    **Default Value**
    N/A
  --is_image_scan
    optional    boolean    body    **Definition**
    Whether to scan images.
    **Constraints**
    N/A
    **Range**
    - **true**: Scan.
    - **false**: Do not scan.
    
    **Default Value**
    N/A
  --login_password
    optional    string    body    **Definition**
    Password of an image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --login_user_name
    optional    string    body    **Definition**
    Username for logging in to the image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --namespace
    optional    string    body    **Definition**
    Organization name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --repository_address
    optional    string    body    **Definition**
    Image repository address.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    **Default Value**
    N/A
  --scan_type
    optional    string    body    **Definition**
    Scan scope.
    **Constraints**
    N/A
    **Range**
    - **local_image**: Local image. This is an image scan parameter.
    - **remote_image**: Remote image repository. This is an image scan parameter.
    - **local_directory**: Local directory. This is an IaC scan parameter.
    - **remote_address**: HTTPS remote address
    - **git_repository_address**: Git repository address
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateCicdConfigurationCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateCicdConfigurationCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cicd_id": "abc",
    "iac_scan_info": {
      "configuration_mode": "local_directory",
      "path": "abc"
    },
    "image_name": "busybox",
    "image_scan_info": {
      "image_name": "abc",
      "image_version": "abc",
      "is_blocking": true,
      "login_password": "abc123",
      "login_user_name": "user",
      "namespace": "namespacexx",
      "pipeline_type": "jenkins",
      "repository_address": "myharbor",
      "scan_type": "local_image"
    },
    "image_version": "v2",
    "is_blocking": true,
    "is_iac_scan": true,
    "is_image_scan": true,
    "login_password": "abc123",
    "login_user_name": "user",
    "namespace": "organization",
    "repository_address": "myharbor",
    "scan_type": "local_image"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateCicdConfigurationCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cicd_command
    string    **Definition**
    CI/CD access configuration command.
    **Range**
    Length: 1 to 1024 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cicd_command": "docker load xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
