# AddRegistry

This API is used to add an image repository.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/registries`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --api_version
    required    string    body    **Definition**
    Image repository API version.
    **Constraints**
    N/A
    **Range**
    - **V1**: V1 version.
    - **V2**: V2 version.
    **Default Value**
    N/A
  --connect_cluster_id
    required    string    body    **Definition**
    Jumper cluster ID. Select a cluster that has been connected to HSS as the jumper cluster. The image synchronization component and scan component run on the selected cluster in task mode to help the server securely obtain your image data and scan for image security risks.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --get_scan_image_channel
    required    string    body    **Definition**
    Method of obtaining the scan component.
    **Constraints**
    N/A
    **Range**
    
    - **Swr**: Access SWR to obtain the scan component.
    - **Other**: Manually upload the scan component to the jumper cluster. If you select this mode, you need to call the /v5/{project_id}/image/registries/image-upload-command API to obtain the image upload command of the scan component.
    **Default Value**
    N/A
  --protocol
    required    string    body    **Definition**
    Protocol type.
    **Constraints**
    N/A
    **Range**
    - **http**: HTTP protocol.
    - **https**: HTTPS protocol.
    **Default Value**
    N/A
  --registry_addr
    required    string    body    **Definition**
    Image Repository Address
    **Constraints**
    URL or IP:Port. Example: myharbor.com
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --registry_name
    required    string    body    **Definition**
    Registry name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --registry_password
    required    string    body    **Definition**
    Password for logging in to the image repository. The password is only used to access the image repository. HSS does not store your image repository password.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --registry_type
    required    string    body    **Definition**
    Image repository type.
    **Constraints**
    N/A
    **Range**
    - **Harbor**: Harbor image repository.
    - **Jfrog**: Jfrog image repository.
    **Default Value**
    N/A
  --registry_username
    required    string    body    **Definition**
    Username for logging in to the image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --namespace
    optional    string    body    **Definition**
    Image repository project, which is used to specify the image repository directory that the scan component is to be uploaded to. This parameter is mandatory if **get_scan_image_channel** is set to **Other**.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS AddRegistry --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddRegistry --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "connect_cluster_id": "value",
    "get_scan_image_channel": "value",
    "namespace": "value",
    "protocol": "value",
    "registry_addr": "value",
    "registry_name": "value",
    "registry_password": "value",
    "registry_type": "value",
    "registry_username": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
