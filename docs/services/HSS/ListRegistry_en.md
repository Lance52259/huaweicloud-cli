# ListRegistry

This API is used to obtain the image repository list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/registries`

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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --registry_addr
    optional    string    query    **Definition**
    Image Repository Address
    **Range**
    Length: 1 to 256 characters
  --registry_id
    optional    string    query    **Definition**
    Registry ID.
    **Range**
    Length: 1 to 64 characters
  --registry_name
    optional    string    query    **Definition**
    Repository Name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --registry_type
    optional    string    query    **Definition**
    Image repository type. If this parameter is not specified, all types are returned by default. To query multiple types, separate them with commas (,).
    **Range**
    - Harbor harbor
    - Jfrog jfrog
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Other**: other repository
  --status
    optional    string    query    **Definition**
    Access Status
    **Constraints**
    N/A
    **Range**
    
    - **success**: The access is successful.
    - **fail**: The access is abnormal.
    - **accessing**: accessing
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRegistry --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRegistry --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "registry_addr": "value",
    "registry_id": "value",
    "registry_name": "value",
    "registry_type": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].id
    string    **Definition**
    Image repository ID.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].registry_name
    string    **Definition**
    Registry name.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Other**: other repository
  data_list.[N].api_version
    string    **Definition**
    Image repository API version.
    **Range**
    - **V1**: V1 version
    - **V2**: V2 version
  data_list.[N].protocol
    string    **Definition**
    Protocol type.
    **Range**
    - **http**: HTTP protocol
    - **https**: HTTPS protocol
  data_list.[N].registry_addr
    string    **Definition**
    Image Repository Address
    **Range**
    Length: 1 to 256 characters
  data_list.[N].registry_username
    string    **Definition**
    Username for logging in to the image repository.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].namespace
    string    **Definition**
    Image repository project, which is used to specify the image repository directory that the scan component is to be uploaded to. This value is returned when **get_scan_image_channel** is set to **Other**.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].connect_cluster_id
    string    **Definition**
    Jumper cluster ID.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].get_scan_image_channel
    string    **Definition**
    Method of obtaining the scan component.
    **Range**
    - **Swr**: Access SWR to obtain the scan component.
    - **Other**: Manually upload the scan component to the jumper cluster.
  data_list.[N].status
    string    **Definition**
    Access Status
    **Range**
    - **success**: The access is successful.
    - **fail**: The access is abnormal.
    - **accessing**: accessing
  data_list.[N].fail_reason
    string    **Definition**
    reason
    **Range**
    - **CREATE_JOB_FAILED**: The cluster access status is abnormal. Check the cluster access status.
    - **REQUEST_API_ERROR**: The network is disconnected, and the image repository fails to be accessed. Check whether the container cluster can access the image repository or retry on the Third-party Image Repository page.
    - **SERVER_ERROR**: Internal system error. Try again later.
  data_list.[N].images_num
    integer    **Definition**
    Number of images.
    **Range**
    0-20000
  data_list.[N].latest_sync_time
    integer    **Definition**
    Last synchronization time, in ms.
    **Range**
    0-9223372036854775807
  total_num
    integer    **Definition**
    Total number.
    **Range**
    0-100
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "api_version": "V1",
      "connect_cluster_id": "db69f3e6-887f-11ef-9825-0255ac1001b6",
      "fail_reason": "REQUEST_API_ERROR",
      "get_scan_image_channel": "Swr",
      "id": "ad7552e3-1eb7-475a-b5a4-3d28262b855e",
      "images_num": 0,
      "latest_sync_time": 1736925890944,
      "protocol": "http",
      "registry_addr": "100.85.219.197:8082",
      "registry_name": "0109test",
      "registry_type": "Jfrog",
      "registry_username": "admin",
      "status": "fail"
    }
  ],
  "total_num": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
