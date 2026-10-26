# ListRegistryImages

This API is used to query the image list of a repository.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/registries/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_latest_scan_time
    optional    integer    query    **Definition**
    End time in the query range of the last scan completion time. The unit is ms.
    **Constraints**
    The value must be later than or equal to **start_latest_scan_time**. If the start time is not specified, the value **0** is used by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
    **Default Value**
    N/A
  --end_latest_sync_time
    optional    integer    query    **Definition**
    End time in the query range of the last synchronization completion time. The unit is ms.
    **Constraints**
    The value must be later than or equal to **start_latest_sync_time**. If the start time is not specified, the value **0** is used by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
    **Default Value**
    N/A
  --end_latest_update_time
    optional    integer    query    **Definition**
    End time in the query range of the last update time. The unit is ms.
    **Constraints**
    The value must be later than or equal to **start_latest_update_time**. If the start time is not specified, the value **0** is used by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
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
  --has_malicious_file
    optional    boolean    query    **Definition**
    Whether there are malicious files
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --has_unsafe_setting
    optional    boolean    query    **Definition**
    Whether there are baseline check risks.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --has_vul
    optional    boolean    query    **Definition**
    Whether there are software vulnerabilities
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --image_size
    optional    integer    query    **Definition**
    Image size
    **Constraints**
    Non-negative integer (bytes)
    **Range**
    0 to 2,147,483,547
    **Default Value**
    N/A
  --image_type
    optional    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: SWR private image
    - **shared_image**: SWR shared image
    - **instance_image**: SWR enterprise edition image
    - **harbor**: Harbor repository image
    - **jfrog **: Jfrog image
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image version
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Enterprise repository instance ID. This parameter can be specified for the SWR enterprise edition. You need to obtain the value from the SWR enterprise edition.
    **Constraints**
    This parameter is valid only for the query on the SWR enterprise edition images.
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --instance_name
    optional    string    query    **Definition**
    Enterprise repository instance name. This parameter can be specified for the SWR enterprise edition. You need to obtain the value from the SWR enterprise edition.
    **Constraints**
    This parameter is valid only for the query on the SWR enterprise edition images.
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --is_multarch
    optional    boolean    query    **Definition**
    Whether it is a multi-architecture image.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --latest_version
    optional    boolean    query    **Definition**
    Display latest image versions only
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    false
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1 to 200
    **Default Value**
    10
  --namespace
    optional    string    query    **Definition**
    Organization name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --registry_name
    optional    string    query    **Definition**
    Repository Name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --risky
    optional    boolean    query    **Definition**
    There are security risks.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    N/A
  --scan_status
    optional    string    query    **Definition**
    Scan status
    **Constraints**
    N/A
    **Range**
    - **unscan**: not scanned
    - **success**: The scan is complete.
    - **scanning**: scanning
    - **failed**: The scan failed.
    - **waiting_for_scan**: waiting for scan
    
    **Default Value**
    N/A
  --severity_level
    optional    string    query    **Definition**
    Image risk level, which is displayed after the image scan is complete.
    **Constraints**
    N/A
    **Range**
    - **Security**: secure
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
    
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    **Constraints**
    N/A
    **Range**
    - **asc**: ascending
      - **desc**: descending
    
    **Default Value**
    Sort in ascending order.
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    **Constraints**
    N/A
    **Range**
    - **latest_scan_time**: latest scan time
    
    **Default Value**
    N/A
  --start_latest_scan_time
    optional    integer    query    **Definition**
    Start time in the query range of the last scan completion time. The unit is ms.
    **Constraints**
    The value must be less than or equal to **end_latest_scan_time**. If the end time is not specified, the current time is used as the end time of the query range by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
    **Default Value**
    N/A
  --start_latest_sync_time
    optional    integer    query    **Definition**
    Start time in the query range of the last synchronization completion time. The unit is ms.
    **Constraints**
    The value must be less than or equal to **end_latest_sync_time**. If the end time is not specified, the current time is used as the end time of the query range by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
    **Default Value**
    N/A
  --start_latest_update_time
    optional    integer    query    **Definition**
    Start time in the query range of the last update time. The unit is ms.
    **Constraints**
    The value must be earlier than or equal to **≤end_latest_update_time**. If the end time is not specified, the current time is used as the end time of the query range by default.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRegistryImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRegistryImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_latest_scan_time": 1,
    "end_latest_sync_time": 1,
    "end_latest_update_time": 1,
    "enterprise_project_id": "value",
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_name": "value",
    "image_size": 1,
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "instance_name": "value",
    "is_multarch": true,
    "latest_version": true,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "registry_name": "value",
    "risky": true,
    "scan_status": "value",
    "severity_level": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_latest_scan_time": 1,
    "start_latest_sync_time": 1,
    "start_latest_update_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRegistryImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of image records that meet the search criteria.
    **Range**
    0 to 2,147,483,547
  data_list.[N].id
    integer    **Definition**
    Unique ID of an image record.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].namespace
    string    **Definition**
    Organization name.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].image_id
    string    **Definition**
    Unique ID of an image.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].image_digest
    string    **Definition**
    Image digest.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **private_image**: SWR private image
    - **shared_image**: SWR shared image
    - **instance_image**: SWR enterprise edition image
    - **harbor**: Harbor repository image
    - **jfrog**: JFrog image
  data_list.[N].registry_id
    string    **Definition**
    Unique ID of the repository that an image belongs to.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].registry_name
    string    **Definition**
    Image repository name.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
  data_list.[N].latest_version
    boolean    Latest Version
  data_list.[N].scan_status
    string    **Definition**
    Scan status
    **Range**
    - **unscan**: not scanned
    - **success**: The scan is complete.
    - **scanning**: The scan is in progress.
    - **failed**: The scan failed.
    - **download_failed**: The download failed.
    - **image_oversized**: The image is too large.
    - **waiting_for_scan**: waiting for scan
  data_list.[N].scan_failed_desc
    string    **Definition**
    Failure cause of the scan.
    **Range**
    The scan failure cause codes and their description are as follows:
    - **unknown_error**: Unknown error.
    - **authentication_failed**: Authentication failed.
    - **download_failed**: The image download failed. Contact technical support.
    - **image_over_sized**: The image is too large and cannot be scanned. Reduce the image size.
    - **get_detail_info_not_found**: Image details failed to be obtained. The image is not found in the repository. Synchronize the latest images.
    - **image_layer_over_sized**: The image has too many layers and cannot be scanned. Reduce the image size.
    - **schema_v1_not_support**: Schema V1 images cannot be scanned. Upgrade to V2.
    - **access_swr_failed**: Failed to access SWR. Contact technical support.
    - **swr_authentication_error**: The SWR authorization is missing. Refer to the image authorization guide to configure permissions.
    - **failed_to_scan_vulnerability**: The vulnerability scan failed.
    - **failed_to_scan_file**: The file scan failed.
    - **failed_to_scan_software**: The software scan failed.
    - **failed_to_check_sensitive_information**: Failed to check sensitive information.
    - **failed_to_check_baseline**: Baseline check failed.
    - **failed_to_check_software_compliance**: The software compliance check failed.
    - **failed_to_query_basic_image_information**: Failed to query the basic image information.
    - **failed_to_check_build_cmd**: Failed to scan the image building instructions.
    - **response_timed_out**: The response timed out.
    - **database_error**: Database error.
    - **failed_to_send_the_scan_request**: Failed to send the scan request.
  data_list.[N].scan_failed_code
    string    **Definition**
    Failure cause code of the scan.
    **Range**
    The scan failure cause codes and their description are as follows:
    - **unknown_error**: Unknown error.
    - **authentication_failed**: Authentication failed.
    - **download_failed**: The image download failed. Contact technical support.
    - **image_over_sized**: The image is too large and cannot be scanned. Reduce the image size.
    - **get_detail_info_not_found**: Image details failed to be obtained. The image is not found in the repository. Synchronize the latest images.
    - **image_layer_over_sized**: The image has too many layers and cannot be scanned. Reduce the image size.
    - **schema_v1_not_support**: Schema V1 images cannot be scanned. Upgrade to V2.
    - **access_swr_failed**: Failed to access SWR. Contact technical support.
    - **swr_authentication_error**: The SWR authorization is missing. Refer to the image authorization guide to configure permissions.
    - **failed_to_scan_vulnerability**: The vulnerability scan failed.
    - **failed_to_scan_file**: The file scan failed.
    - **failed_to_scan_software**: The software scan failed.
    - **failed_to_check_sensitive_information**: Failed to check sensitive information.
    - **failed_to_check_baseline**: Baseline check failed.
    - **failed_to_check_software_compliance**: The software compliance check failed.
    - **failed_to_query_basic_image_information**: Failed to query the basic image information.
    - **failed_to_check_build_cmd**: Failed to scan the image building instructions.
    - **response_timed_out**: The response timed out.
    - **database_error**: Database error.
    - **failed_to_send_the_scan_request**: Failed to send the scan request.
  data_list.[N].image_size
    integer    **Definition**
    Image size
    **Range**
    The value ranges from 0 to 2,147,483,547, in bytes.
  data_list.[N].latest_update_time
    integer    **Definition**
    Last update time of the image tag, in ms.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last scanned, in ms.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
  data_list.[N].latest_sync_time
    integer    **Definition**
    Last synchronization time, in ms.
    **Range**
    Value range: 0 to 9223372036854775807 ms (from 1970-01-01 00:00:00, UTC time)
  data_list.[N].vul_num
    integer    **Definition**
    Total number of vulnerabilities detected during image scan.
    **Range**
    The value ranges from 0 to 2,147,483,647.
  data_list.[N].unsafe_setting_num
    integer    **Definition**
    Number of settings that failed the baseline check
    **Range**
    The value ranges from 0 to 2,147,483,647.
  data_list.[N].malicious_file_num
    integer    **Definition**
    Total number of malicious files detected during image scan.
    **Range**
    The value ranges from 0 to 2,147,483,647.
  data_list.[N].domain_name
    string    **Definition**
    Owner (shared image parameter)
    **Range**
    Length: 0 to 128
  data_list.[N].shared_status
    string    **Definition**
    Shared image status.
    **Range**
    - **expired**: expired
    - **effective**: valid
  data_list.[N].scannable
    boolean    Scan or Not
  data_list.[N].is_multiple_arch
    boolean    Whether it is a multi-architecture image.
  data_list.[N].instance_name
    string    **Definition**
    Name of the repository instance that the SWR enterprise edition image belongs to.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].instance_id
    string    **Definition**
    Unique ID of the repository instance that the SWR enterprise edition image belongs to.
    **Range**
    It can contain 0 to 64 characters.
  data_list.[N].instance_url
    string    **Definition**
    Enterprise image instance URL
    **Range**
    Length: 0 to 256
  data_list.[N].severity_level
    string    **Definition**
    Image risk level, which is displayed after the image scan is complete.
    **Range**
    - **Security**: secure
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
  data_list.[N].association_images.[N].id
    integer    **Definition**
    Unique ID of the record of a multiple-architecture associated image.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].association_images.[N].image_id
    string    **Definition**
    Unique ID of a multiple-architecture associated image.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].association_images.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].association_images.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].association_images.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **private_image**: SWR private image
    - **shared_image**: SWR shared image
    - **instance_image**: SWR enterprise edition image
    - **harbor**: Harbor repository image
    - **jfrog**: JFrog image
  data_list.[N].association_images.[N].namespace
    string    **Definition**
    Organization name.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].association_images.[N].image_digest
    string    **Definition**
    Image digest.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].association_images.[N].scan_status
    string    **Definition**
    Scan status
    **Range**
    - **unscan**: not scanned
    - **success**: The scan is complete.
    - **scanning**: The scan is in progress.
    - **failed**: The scan failed.
    - **download_failed**: The download failed.
    - **image_oversized**: The image is too large.
    - **waiting_for_scan**: waiting for scan
  data_list.[N].association_images.[N].vul_num
    integer    **Definition**
    Number of vulnerabilities
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].association_images.[N].unsafe_setting_num
    integer    **Definition**
    Number of settings that failed the baseline check
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].association_images.[N].malicious_file_num
    integer    **Definition**
    Number of malicious files
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "id": 111,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "centos7",
      "image_size": 1000,
      "image_type": "private_image",
      "image_version": "common",
      "instance_id": "",
      "instance_name": "",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_status": "success",
      "scannable": true,
      "unsafe_setting_num": 1,
      "vul_num": 111
    },
    {
      "domain_name": "scc_cgs_XXX",
      "id": 222,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "mysql",
      "image_size": 1000,
      "image_type": "shared_image",
      "image_version": "5.5",
      "instance_id": "",
      "instance_name": "",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_failed_code": "authentication_failed",
      "scan_failed_desc": "Authentication failed.",
      "scan_status": "failed",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 0,
      "vul_num": 0
    },
    {
      "domain_name": "scc_cgs_XXX",
      "id": 333,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "mysql",
      "image_size": 1000,
      "image_type": "shared_image",
      "image_version": "5.5",
      "instance_id": "",
      "instance_name": "Enterprise instance name",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_status": "success",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 1,
      "vul_num": 111
    }
  ],
  "total_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
