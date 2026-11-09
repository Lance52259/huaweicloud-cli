# CreateManualImageScanTask

This API is used to create a scan job.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/image-scan/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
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
  --global_image_type
    optional    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    
    **Default Value**
    registry
  --image_info.[N].id
    optional    integer    body    id
  --image_info.[N].image_digest
    optional    string    body    Image digest.
  --image_info.[N].image_id
    optional    string    body    image id
  --image_info.[N].image_name
    optional    string    body    Image name
  --image_info.[N].image_version
    optional    string    body    Image version
  --image_info.[N].instance_id
    optional    string    body    Enterprise instance ID
  --image_info.[N].instance_url
    optional    string    body    Downloading the enterprise image URL
  --image_info.[N].namespace
    optional    string    body    Namespaces
  --image_info.[N].registry_id
    optional    string    body    Image repository ID.
  --image_info.[N].registry_name
    optional    string    body    Image repository name.
  --image_info.[N].registry_type
    optional    string    body    **Definition**
    Image repository type.
    **Constraints**
    N/A
    **Range**
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
    - **Local**: local image
    **Default Value**
    N/A
  --is_all
    optional    boolean    body    **Definition**
    Scan all images.
    **Constraints**
    N/A
    **Range**
    - **true**: All images are scanned. All images or images of a specified image repository type can be scanned. If images of a specified image repository type are scanned, you need to set the **image_type** field in **query_info**.
    - **false**: Specified images are scanned. You need to set the **image_info** field.
    **Default Value**
    N/A
  --query_info.app_name
    optional    string    body    **Definition**
    Software name.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    
    **Default Value**
    N/A
  --query_info.cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.container_id
    optional    string    body    **Definition**
    Container ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.container_name
    optional    string    body    **Definition**
    Container name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.end_latest_scan_time
    optional    integer    body    **Definition**
    End date of the latest scan completion time, in ms.
    **Constraints**
    N/A
    **Range**
    Value range: 0 to 9223372036854775807.
    
    **Default Value**
    N/A
  --query_info.end_latest_update_time
    optional    integer    body    **Definition**
    Creation end date, in ms.
    **Constraints**
    N/A
    **Range**
    Value range: 0 to 9223372036854775807.
    
    **Default Value**
    N/A
  --query_info.has_vul
    optional    boolean    body    **Definition**
    Whether there are software vulnerabilities
    **Constraints**
    N/A
    **Range**
    - **true**: A software vulnerability exists.
    - **false**: No software vulnerability exists.
    
    **Default Value**
    N/A
  --query_info.host_id
    optional    string    body    **Definition**
    Server ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.host_name
    optional    string    body    **Definition**
    Server Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.image_name
    optional    string    body    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    
    **Default Value**
    N/A
  --query_info.image_size
    optional    integer    body    **Definition**
    Image size
    **Constraints**
    N/A
    **Range**
    Value range: 0 to 9223372036854775807.
    
    **Default Value**
    N/A
  --query_info.image_type
    optional    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: SWR private image repository
    - **shared_image**: SWR shared image repository
    - **instance_image**: SWR enterprise repository
    - **harbor**: Harbor repository
    - **jfrog**: JFrog repository
    
    **Default Value**
    N/A
  --query_info.image_version
    optional    string    body    **Definition**
    Image tag.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    
    **Default Value**
    N/A
  --query_info.local_image_type
    optional    string    body    **Definition**
    Local image type
    **Constraints**
    N/A
    **Range**
    - **swr_image**: SWR image
    - **other_image**: other image
    
    **Default Value**
    N/A
  --query_info.namespace
    optional    string    body    **Definition**
    Organization
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    
    **Default Value**
    N/A
  --query_info.pod_id
    optional    string    body    **Definition**
    pod id
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 64 characters.
    
    **Default Value**
    N/A
  --query_info.pod_name
    optional    string    body    **Definition**
    POD name
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 512 characters.
    
    **Default Value**
    N/A
  --query_info.private_ip
    optional    string    body    **Definition**
    New Private IP Address
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.public_ip
    optional    string    body    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --query_info.scan_status
    optional    string    body    **Definition**
    Scan status
    **Constraints**
    N/A
    **Range**
    - **unscan**: not scanned
    - **success**: The scan is complete.
    - **scanning**: scanning
    - **failed**: The scan failed.
    - **download_failed**: The download failed.
    - **image_oversized**: The image is too large.
    
    **Default Value**
    N/A
  --query_info.start_latest_scan_time
    optional    integer    body    **Definition**
    The start time of latest scan completion, in ms.
    **Constraints**
    N/A
    **Range**
    Value range: 0 to 9223372036854775807.
    
    **Default Value**
    N/A
  --query_info.start_latest_update_time
    optional    integer    body    **Definition**
    Creation start date, in ms.
    **Constraints**
    N/A
    **Range**
    Value range: 0 to 9223372036854775807.
    
    **Default Value**
    N/A
  --rate_limit
    optional    integer    body    **Definition**
    Rate limit for scanning third-party image repositories (unit: number/hour). This parameter does not take effect for other image repositories.
    **Constraints**
    N/A
    **Range**
    0 to 1000. The value 0 indicates no limit.
    
    **Default Value**
    N/A
  --scan_scope
    optional    integer    body    **Definition**
    Risk type
    **Constraints**
    N/A
    **Range**
    - **0**: none
    - **0x7fffffff**: all
    - **0x000f0000**: vulnerability
    - **0x0000f000**: baseline check
    - **0x00000f00**: malicious file
    - **0x000000f0**: sensitive information
    - **0x0000000f**: software compliance
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateManualImageScanTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateManualImageScanTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_info": [
      {
        "id": 0,
        "image_digest": "string",
        "image_id": "string",
        "image_name": "image_name",
        "image_version": "image_version",
        "instance_id": "string",
        "instance_url": "string",
        "namespace": "namespace",
        "registry_id": "registry_id",
        "registry_name": "registry_name",
        "registry_type": "Harbor"
      }
    ],
    "is_all": true,
    "query_info": {
      "app_name": "string",
      "cluster_id": "string",
      "container_id": "string",
      "container_name": "string",
      "end_latest_scan_time": 0,
      "end_latest_update_time": 0,
      "has_vul": true,
      "host_id": "string",
      "host_name": "string",
      "image_name": "string",
      "image_size": 0,
      "image_type": "string",
      "image_version": "string",
      "local_image_type": "string",
      "namespace": "string",
      "pod_id": "string",
      "pod_name": "string",
      "private_ip": "string",
      "public_ip": "string",
      "scan_status": "string",
      "start_latest_scan_time": 0,
      "start_latest_update_time": 0
    },
    "rate_limit": 0,
    "scan_scope": 16777215
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateManualImageScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
