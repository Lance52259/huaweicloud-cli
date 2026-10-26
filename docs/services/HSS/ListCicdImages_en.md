# ListCicdImages

This API is used to query the CI/CD image list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/cicd/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cicd_name
    optional    string    query    **Definition**
    CI/CD name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    **Default Value**
    N/A
  --end_latest_scan_time
    optional    integer    query    **Definition**
    End date of the latest scan completion time, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
    **Default Value**
    N/A
  --end_latest_update_time
    optional    integer    query    **Definition**
    Creation end date, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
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
    - **true**
    - **false**
    
    **Default Value**
    N/A
  --has_unsafe_setting
    optional    boolean    query    **Definition**
    Whether there are baseline checks.
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
    **Default Value**
    N/A
  --has_vul
    optional    boolean    query    **Definition**
    Whether there are software vulnerabilities
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
    **Default Value**
    N/A
  --image_id
    optional    string    query    **Definition**
    CI/CD image identifier.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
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
    N/A
    **Range**
    Minimum value: 0; maximum value: 2147483547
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
  --latest_version
    optional    boolean    query    **Definition**
    Display latest image versions only
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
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
  --pipeline_type
    optional    string    query    **Definition**
    Pipeline type.
    **Constraints**
    N/A
    **Range**
    - **jenkins**: Jenkins pipeline
    - **codearts**: CodeArts pipeline
    
    **Default Value**
    N/A
  --risky
    optional    boolean    query    **Definition**
    There are security risks.
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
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
    - **scanning**: The scan is in progress.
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
    The start time of latest scan completion, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
    **Default Value**
    N/A
  --start_latest_update_time
    optional    integer    query    **Definition**
    Creation start date, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCicdImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCicdImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cicd_name": "value",
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "enterprise_project_id": "value",
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_id": "value",
    "image_name": "value",
    "image_size": 1,
    "image_version": "value",
    "latest_version": true,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "pipeline_type": "value",
    "risky": true,
    "scan_status": "value",
    "severity_level": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCicdImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of CI/CD images
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].image_id
    string    **Definition**
    CI/CD image identifier.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].cicd_name
    string    **Definition**
    CI/CD name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].namespace
    string    **Definition**
    Namespace
    **Range**
    Length: 0 to 64 characters
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 128 characters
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
  data_list.[N].registry_name
    string    **Definition**
    Image repository name.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **cicd **: CI/CD image
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **cicd **: CI/CD image
  data_list.[N].latest_version
    boolean    **Definition**
    Whether the version is the latest.
    **Range**
    - **true**
    - **false**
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
    Cause of the scan failure. The options are as follows:
    - Unknown error.
    - Authentication failed.
    - Image download failed. Contact technical support.
    - The image is too large and cannot be scanned. Reduce the image size.
    - Image details failed to be obtained. The image is not found in the repository. Synchronize the latest images.
    - The image has too many layers and cannot be scanned. Reduce the image size.
    - Vulnerability scan failed.
    - File scan failed.
    - Software scan failed.
    - Failed to check sensitive information.
    - Baseline check failed.
    - Software compliance check failed.
    - Failed to query basic image information.
    - Response timed out.
    - Database error.
    - Failed to send the scan request.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].scan_failed_code
    string    **Definition**
    Cause code of the scan failure. The options are as follows:
      - **unknown_error**
      - **authentication_failed**
      - **download_failed**
      - **image_over_sized**
      - **get_detail_info_not_found**
      - **image_layer_over_sized**
      - **failed_to_scan_vulnerability**
      - **failed_to_scan_file**
      - **failed_to_scan_software**
      - **failed_to_check_sensitive_information**
      - **failed_to_check_baseline**
      - **failed_to_check_software_compliance**
      - **failed_to_query_basic_image_information**
      - **response_timed_out**
      - **database_error**
      - **failed_to_send_the_scan_request**
    **Range**
    Length: 0 to 64 characters
  data_list.[N].image_size
    integer    **Definition**
    Image size.
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].latest_update_time
    integer    **Definition**
    Last update time of the image tag, in ms.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last scanned, in ms.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].vul_num
    integer    **Definition**
    Number of vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].unsafe_setting_num
    integer    **Definition**
    Number of settings that failed the baseline check
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].malicious_file_num
    integer    **Definition**
    Number of malicious files
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].severity_level
    string    **Definition**
    Image risk level, which is displayed after the image scan is complete.
    **Range**
    - **Security**: secure
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
  data_list.[N].pipeline_type
    string    **Definition**
    Pipeline type.
    **Range**
    - **jenkins**: Jenkins pipeline
    - **codearts**: CodeArts pipeline
    minLength: 1
    maxLength: 32
    x-example: "jenkins"
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "centos7",
      "image_size": 1000,
      "image_type": "cicd",
      "image_version": "common",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "pipeline_type": "jenkins",
      "scan_status": "success",
      "unsafe_setting_num": 1,
      "vul_num": 111
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
