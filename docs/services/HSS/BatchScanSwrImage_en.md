# BatchScanSwrImage

This API is used to scan images in the image repository in batches. (Deprecated)

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/batch-scan`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --image_type
    required    string    body    Image type. Its value can be:
    - **private_image**: SWR private image repository
    - **shared_image**: SWR shared image repository
    - **instance_image**: SWR enterprise repository
  --end_latest_scan_time
    optional    integer    body    End date of the latest scan completion time, in ms.
  --end_latest_update_time
    optional    integer    body    Creation end date, in ms.
  --image_info_list.[N].image_name
    optional    string    body    Image name
  --image_info_list.[N].image_version
    optional    string    body    Image tag
  --image_info_list.[N].instance_id
    optional    string    body    Enterprise instance ID
  --image_info_list.[N].instance_url
    optional    string    body    Downloading the enterprise image URL
  --image_info_list.[N].namespace
    optional    string    body    Namespace
  --image_name
    optional    string    body    Image name
  --image_size
    optional    integer    body    Image size
  --image_version
    optional    string    body    Image tag
  --latest_version
    optional    boolean    body    Display latest image versions only
  --namespace
    optional    string    body    Organization name
  --operate_all
    optional    boolean    body    If this parameter is set to true, all filter criteria can be used for full query. If image_info_list is empty, this parameter is mandatory.
  --repo_type
    optional    string    body    Repository type. (Deprecated)
  --scan_status
    optional    string    body    Scan status. The options are as follows:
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

1. Run `hcloud HSS BatchScanSwrImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchScanSwrImage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "image_info_list": [
      {
        "image_name": "value",
        "image_version": "value",
        "instance_id": "value",
        "instance_url": "value",
        "namespace": "value"
      }
    ],
    "image_name": "value",
    "image_size": 1,
    "image_type": "value",
    "image_version": "value",
    "latest_version": true,
    "namespace": "value",
    "operate_all": true,
    "repo_type": "value",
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

```bash
hcloud HSS BatchScanSwrImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
