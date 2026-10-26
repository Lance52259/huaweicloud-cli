# ListImageLocal

This API is used to query the local image list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/local-repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    optional    string    query    **Definition**
    Name of the application software (such as Nginx and MySQL) deployed in the local image. It is used to filter the local image that contains a specified application.
    **Constraints**
    Fuzzy match is supported. The value is case-sensitive. This parameter is valid only for images of identified applications.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  --container_id
    optional    string    query    **Definition**
    Unique ID (Docker container ID) of the container associated with a local image. It is used to accurately filter the local image associated with a specified container.
    **Constraints**
    Exact match. This parameter is valid only for images associated with a container.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  --container_name
    optional    string    query    **Definition**
    Name of the container associated with a local image. It is used to filter the local image associated with a specified container.
    **Constraints**
    Fuzzy match is supported. The value is case-sensitive. This parameter is valid only for images associated with containers.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens, underscores, and periods.
    **Default Value**
    None
  --end_latest_scan_time
    optional    integer    query    **Definition**
    Ending of the last scan completion time (Unix timestamp, in ms) of a local image version. It is used together with **start_latest_scan_time** to specify the time range for filtering.
    **Time Format**
    Unix timestamp (accurate to milliseconds)
    **Constraints**
    This parameter is valid only for images whose **scan_status** is **success**. The value must be greater than **start_latest_scan_time**.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
  --end_latest_update_time
    optional    integer    query    **Definition**
    Ending of the last update time (Unix timestamp, in ms) of a local image version. It is used together with **start_latest_update_time** to specify the time range for filtering.
    **Time Format**
    Unix timestamp (for example, 1709973506292 indicates 2024-03-08 15:18:26).
    **Constraints**
    This parameter must be used together with **start_latest_update_time** and be earlier than **start_latest_update_time**. Otherwise, the filtering is invalid.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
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
  --has_container
    optional    boolean    query    **Definition**
    Whether a local image is associated with a container.
    **Range**
    - **true**: The image is associated with a container.
    - **false**: The image is not associated with a container.
    **Default Value**
    None (Items are not filtered by container association status.)
  --has_vul
    optional    boolean    query    **Definition**
    It specifies whether to filter local images that have software vulnerabilities. **true** indicates that images with vulnerabilities are filtered. **false** indicates that images without vulnerabilities are filtered.
    **Constraints**
    This parameter is valid only for images whose **scan_status** is **success**. Unscanned images are not filtered.
    **Range**
    **true** (vulnerabilities detected), **false** (no vulnerabilities detected)
    **Default Value**
    None (Items are not filtered by vulnerability status.)
  --host_id
    optional    string    query    **Definition**
    Unique ID of the cloud server associated with a local image. It is used to accurately filter the local image associated with a specified server.
    **Constraints**
    Exact match. This parameter is valid only for images associated with a server.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, and hyphens (-).
    **Default Value**
    None
  --host_ip
    optional    string    query    **Definition**
    Public or private IP address of the server associated with a local image. It is used to filter the local image associated with a specified server.
    **Constraints**
    IPv4 addresses are supported. Exact match is applied. Multiple IP addresses are queried in batches at the service layer.
    **Range**
    A string in IPv4 format.
    **Default Value**
    None
  --host_name
    optional    string    query    **Definition**
    Name of the cloud server associated with a local image. It is used to filter the local image associated with a specified server.
    **Constraints**
    Fuzzy match is supported. The value is case-sensitive. This parameter is valid only for images associated with servers.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_). Special characters are not allowed.
    **Default Value**
    None
  --image_name
    optional    string    query    **Definition**
    Local image name, which is used to filter the list of local images with a specified name.
    **Constraints**
    Partial matching is supported. For example, if **web** is entered, all images whose names contain **web** can be matched. The value is case sensitive.
    **Range**
    The value can contain 1 to 256 characters, including letters, numbers, hyphens (-), underscores (_), and periods (.). Special characters, including @#$%, are not allowed.
    **Default Value**
    None
  --image_size
    optional    integer    query    **Definition**
    Size of a local image, in bytes. It is used to filter images of a specified size (exact match).
    **Constraints**
    Only exact match is supported. If range filtering is required, adaptation at the service layer is required.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807 (about 9 EB).
    **Default Value**
    None
  --image_version
    optional    string    query    **Definition**
    Local image version, which is used to filter the local image of a specified version. This parameter must be used together with **image_name**.
    **Constraints**
    This parameter is valid only when **image_name** is specified. Otherwise, the filter criteria do not take effect.
    **Range**
    The value can contain 1 to 128 characters, including letters, numbers, hyphens, underscores, periods, and colons.
    **Default Value**
    None
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --local_image_type
    optional    string    query    **Definition**
    Storage source type of a local image. It is used to filter local images of different sources.
    **Constraints**
    The value must be within the specified range and is case sensitive. Otherwise, an empty result will be returned.
    **Range**
     - **other_image**: non-SWR image
     - **swr_image**: SWR image
    **Default Value**
    None
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --pod_id
    optional    string    query    **Definition**
    Unique ID of the Kubernetes pod associated with a local image. It is used to accurately filter the local image associated with a specified pod.
    **Constraints**
    Exact match. This parameter is valid only for images associated with pods in the Kubernetes environment.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, and hyphens (-).
    **Default Value**
    None
  --pod_name
    optional    string    query    **Definition**
    Name of the Kubernetes pod associated with a local image. It is used to filter the local image associated with a specified pod.
    **Constraints**
    Fuzzy match is supported. The value is case-sensitive. This parameter is valid only for images associated with pods in the Kubernetes environment.
    **Range**
    The value is a string of 1 to 63 characters, including letters, numbers, and hyphens (-), and cannot start or end with a hyphen (-).
    **Default Value**
    None
  --scan_status
    optional    string    query    **Definition**
    Security scan status of a local image. It is used to filter images with a specified scan status.
    **Constraints**
    The value must be within the specified range and is case sensitive. Otherwise, an empty result will be returned.
    **Range**
      - unscan
      - success
      - scanning
      - failed
      - waiting_for_scan
    **Default Value**
    None
  --start_latest_scan_time
    optional    integer    query    **Definition**
    Beginning of the last scan completion time (Unix timestamp, in ms) of a local image version. It is used together with **end_latest_scan_time** to specify the time range for filtering.
    **Time Format**
    Unix timestamp (accurate to milliseconds)
    **Constraints**
    This parameter is valid only for images whose **scan_status** is **success**. It must be used together with **end_latest_scan_time**.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
  --start_latest_update_time
    optional    integer    query    **Definition**
    Beginning of the last update time (Unix timestamp, in ms) of a local image version. It is used together with **end_latest_update_time** to specify the time range for filtering.
    **Time Format**
    Unix timestamp (for example, 1697509433000 indicates 2023-10-16 10:23:53).
    **Constraints**
    This parameter must be used together with **end_latest_update_time** and be earlier than **end_latest_update_time**. Otherwise, the filtering is invalid.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageLocal --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageLocal --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "container_id": "value",
    "container_name": "value",
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "enterprise_project_id": "value",
    "has_container": true,
    "has_vul": true,
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "image_name": "value",
    "image_size": 1,
    "image_version": "value",
    "limit": 1,
    "local_image_type": "value",
    "offset": 1,
    "pod_id": "value",
    "pod_name": "value",
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageLocal --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of local images that meet all filter criteria. It is used to calculate the total number of pages.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].image_id
    string    **Definition**
    Unique ID of the local image, which is used to query image details and perform scans.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, and hyphens (-). It must comply with the UUID format.
  data_list.[N].image_digest
    string    **Definition**
    Encrypted digest (using SHA-256) of the local image, which is used to uniquely identify the image content and prevent tampering.
    **Range**
    The value can contain 64 to 128 characters. It starts with **sha256:**, followed by a hexadecimal string. Example: **sha256:ce0b5d91b072730d0bc9518f11efd07eb7fdb9f43251e11a96cab5b1918b7044**
  data_list.[N].image_version
    string    **Definition**
    Image version
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].local_image_type
    string    **Definition**
    Storage source type of a local image. It indicates whether the image is from Huawei Cloud SWR.
    **Range**
    **swr_image**: image from Huawei Cloud SWR
    **other_image**: non-SWR image
  data_list.[N].scan_status
    string    **Definition**
    Security scan status of a local image. It indicates whether the image has been scanned.
    **Range**
    Scan status. Its value can be:
    - unscan
    - success
      - scanning
      - **failed**
    - waiting
  data_list.[N].image_size
    integer    **Definition**
    Actual storage size of a local image, in bytes.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807 (about 9 EB).
  data_list.[N].latest_update_time
    integer    **Definition**
    Last update time of a local image tag, that is, the timestamp when the image is created or updated.
    **Range**
    Unix timestamp (unit: ms). The value ranges from 0 to 9223372036854775807.
  data_list.[N].latest_scan_time
    integer    **Definition**
    Timestamp of the last security scan of a local image. If no scan is performed, the value of this field may be 0 or empty.
    **Range**
    Unix timestamp (unit: ms). The value ranges from 0 to 9223372036854775807. If no scans have been performed, the value is 0.
  data_list.[N].vul_num
    integer    **Definition**
    Total number of software vulnerabilities detected in local images, including high-, medium-, and low-risk vulnerabilities.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].unsafe_setting_num
    integer    **Definition**
    Number of local image check items that failed the security baseline check. It reflects the image configuration compliance.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].malicious_file_num
    integer    **Definition**
    Total number of malicious files (such as viruses and Trojans) detected in local images.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].host_num
    integer    **Definition**
    Total number of cloud servers associated with the local image.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].container_num
    integer    **Definition**
    Total number of containers created or associated with the local image.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].component_num
    integer    **Definition**
    Total number of software components (such as dependency libraries and applications) contained in the local image.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].scan_failed_desc
    string    **Definition**
    If **scan_status** is **failed**, this field indicates the specific reason why the scan failed. If the scan is not failed, this field is left blank.
    **Range**
    - **unknown_error**: Unknown error.
      - failed_to_match_agent: The container edition is not enabled for the server, or the agent of the server is offline.
      - create_container_failed: The container fails to be created.
    - get_container_info_failed: The container information fails to be obtained.
      - docker_offline: The docker engine is offline.
      - get_docker_root_failed: The root file system of the container fails to be obtained.
      - image_not_exist_or_docker_api_fault: The image does not exist or the Docker API is abnormal.
      - huge_image: The image is too large.
      - docker_root_in_nfs: The root directory of the container is mounted to the network.
    - response_timed_out: The response timed out.
  data_list.[N].severity_level
    string    **Definition**
    Risk level evaluated based on the image vulnerabilities, baseline violations, and malicious files.
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].host_name
    string    **Definition**
    Name of the cloud server where an application protection event belongs. It is used to identify the event source server.
    **Range**
    The value contains 1 to 64 characters. It can contain letters, numbers, hyphens (-), and underscores (_), and must comply with the Huawei Cloud ECS naming rules.
  data_list.[N].host_id
    string    **Definition**
    Host ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the HSS agent installed on the server where the local image is located, which is used to associate agent operations.
    **Range**
    The value can contain 1 to 128 characters, including letters, numbers, hyphens (-), and underscores (_).
  data_list.[N].non_scan_reason
    string    **Definition**
    It specifies the reason why a local image cannot be scanned (for example, the image format is not supported or the permission is insufficient). If this parameter is left blank, the image can be scanned.
    **Range**
    The value can contain 0 to 1024 characters, including letters, numbers, common punctuations, and spaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "1c1d073c5fc403eb0d9c3088bc49da4e015586fd4864513a2fd81afedce282d4",
      "component_num": 146,
      "container_num": 5,
      "host_id": "9ad79426-992c-4be4-a2d1-dfd3a75b7c14",
      "host_name": "myhost",
      "host_num": 0,
      "image_digest": "sha256:ce0b5d91b072730d0bc9518f11efd07eb7fdb9f43251e11a96cab5b1918b7044",
      "image_id": "f757deea-781e-45ec-90ec-f199249890df",
      "image_name": "webshell-ljx",
      "image_size": 215304488,
      "image_version": "v1",
      "latest_scan_time": 1709973506292,
      "latest_update_time": 1697509433000,
      "local_image_type": "swr_image",
      "scan_status": "success",
      "severity_level": "High",
      "vul_num": 77
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
