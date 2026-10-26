# ListSwrImageRepository

This API is used to query the image list in the SWR image repository. To synchronize the latest images from SWR, call the API for synchronizing images from SWR first.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/swr-repository`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --image_type
    required    string    query    Image type. The options are as follows:
      - private_image: private image repository
      - shared_image: shared image repository
      - local_image
      - instance_image: enterprise image
  --end_latest_scan_time
    optional    integer    query    End date of the latest scan completion time, in ms.
  --end_latest_update_time
    optional    integer    query    Creation end date, in ms.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --has_malicious_file
    optional    boolean    query    Whether there are malicious files
  --has_unsafe_setting
    optional    boolean    query    Whether baseline check exists
  --has_vul
    optional    boolean    query    Whether there are software vulnerabilities
  --image_name
    optional    string    query    Image name
  --image_size
    optional    integer    query    Image size
  --image_version
    optional    string    query    Image tag
  --instance_id
    optional    string    query    Enterprise repository instance ID. This API is not required for SWR shared edition.
  --instance_name
    optional    string    query    Enterprise image instance name
  --latest_version
    optional    boolean    query    Display latest image versions only
  --limit
    optional    integer    query    Number of records on each page
  --namespace
    optional    string    query    Organization name
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --scan_status
    optional    string    query    Scan status. Its value can be:
      - unscan
      - success
      - scanning
      - failed
      - waiting_for_scan
  --start_latest_scan_time
    optional    integer    query    Start date of latest scan completion time, in ms.
  --start_latest_update_time
    optional    integer    query    Creation start date, in ms.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListSwrImageRepository --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSwrImageRepository --skeleton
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
    "latest_version": true,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListSwrImageRepository --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number
  data_list.[N].id
    integer    id
  data_list.[N].namespace
    string    Namespace
  data_list.[N].image_name
    string    Image name
  data_list.[N].image_id
    string    Image ID
  data_list.[N].image_digest
    string    Image digest
  data_list.[N].image_version
    string    Image tag
  data_list.[N].image_type
    string    Image type. The options are as follows:
      - private_image
      - shared_image
  data_list.[N].latest_version
    boolean    Check whether the version is the latest.
  data_list.[N].scan_status
    string    Scan status. The options are as follows:
      - unscan
      - success
      - scanning
      - failed
      - download_failed
      - image_oversized
      - waiting_for_scan
  data_list.[N].scan_failed_desc
    string    Cause of the scanning failure. The options are as follows**:
      - **unknown_error**
      - **authentication_failed**
      - **download_failed**: Failed to download the image.
      - **image_over_sized**: The size of the image exceeds the maximum.
      - **image_oversized**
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
  data_list.[N].image_size
    integer    Image size
  data_list.[N].latest_update_time
    integer    Last update time of the image version, in ms.
  data_list.[N].latest_scan_time
    integer    Latest scan time, in ms.
  data_list.[N].vul_num
    integer    Vulnerabilities
  data_list.[N].unsafe_setting_num
    integer    Number of failed baseline scans
  data_list.[N].malicious_file_num
    integer    Number of malicious files
  data_list.[N].domain_name
    string    Owner (shared image parameter)
  data_list.[N].shared_status
    string    The status of a shared image. The value can be:
      - expired
      - effective
  data_list.[N].scannable
    boolean    Scannable or not
  data_list.[N].instance_name
    string    Enterprise image instance name
  data_list.[N].instance_id
    string    Enterprise image instance ID
  data_list.[N].instance_url
    string    Enterprise image instance URL
  data_list.[N].association_images.[N].image_name
    string    Image name
  data_list.[N].association_images.[N].image_version
    string    Image tag
  data_list.[N].association_images.[N].image_type
    string    Image type
  data_list.[N].association_images.[N].namespace
    string    Namespace
  data_list.[N].association_images.[N].image_digest
    string    Image digest
  data_list.[N].association_images.[N].scan_status
    string    Scan status. The options are as follows:
      - unscan
      - success
      - scanning
      - failed
      - download_failed
      - image_oversized
      - waiting_for_scan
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
      "scan_status": "success",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 1,
      "vul_num": 111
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
