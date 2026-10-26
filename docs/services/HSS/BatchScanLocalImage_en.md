# BatchScanLocalImage

This API is used to scan local images.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/local/batch-scan`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --end_latest_scan_time
    optional    integer    body    End date of the latest scan completion time, in ms.
  --end_latest_update_time
    optional    integer    body    Creation end date, in ms.
  --image_info_list.[N].image_digest
    optional    string    body    Image abstract.
  --image_info_list.[N].image_id
    optional    string    body    Image ID
  --image_info_list.[N].image_name
    optional    string    body    Image name
  --image_info_list.[N].image_version
    optional    string    body    Image version
  --image_name
    optional    string    body    Image Name
  --image_size
    optional    integer    body    Image size
  --image_version
    optional    string    body    Image version
  --local_image_type
    optional    string    body    Image type. Its value can be:
      - **other_image**
      - **swr_image**
  --operate_all
    optional    boolean    body    Whether to scan all local images. **true**: yes; other values: no
  --scan_status
    optional    string    body    Scan status. Its value can be:
      - unscan
      - success
      - scanning
      - failed
      - download_failed
      - image_oversized
  --start_latest_scan_time
    optional    integer    body    Start date of latest scan completion time, in ms.
  --start_latest_update_time
    optional    integer    body    Creation start date, in ms.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchScanLocalImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchScanLocalImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "image_info_list": [
      {
        "image_digest": "value",
        "image_id": "value",
        "image_name": "value",
        "image_version": "value"
      }
    ],
    "image_name": "value",
    "image_size": 1,
    "image_version": "value",
    "local_image_type": "value",
    "operate_all": true,
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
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
hcloud HSS BatchScanLocalImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
