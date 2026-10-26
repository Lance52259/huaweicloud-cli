# ListGeneralImageVulOperations

This API is used to view the handling history of an image vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/vulnerability/handle-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    
    **Default Value**
    N/A
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Application name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --app_version
    optional    string    query    **Definition**
    Application version.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --handle_type
    optional    string    query    **Definition**
    Operation type.
    **Constraints**
    N/A
    **Range**
    - **ignore**: Ignore
    - **not_ignore**: unignore
    - add_to_whitelist: added to the whitelist
    
    **Default Value**
    N/A
  --image_id
    optional    string    query    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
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
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --remark
    optional    string    query    **Definition**
    Remarks.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Vulnerability status.
    **Constraints**
    N/A
    **Range**
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
    
    **Default Value**
    N/A
  --user_name
    optional    string    query    **Definition**
    The user who handled it.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListGeneralImageVulOperations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListGeneralImageVulOperations --skeleton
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
    "app_version": "value",
    "enterprise_project_id": "value",
    "handle_type": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "remark": "value",
    "status": "value",
    "user_name": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListGeneralImageVulOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].user_name
    string    **Definition**
    The user who handled it.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].handle_time
    integer    Handling time, in ms.
  data_list.[N].handle_type
    string    **Definition**
    Operation Type
    **Range**
    - **ignore**: Ignore
    - **not_ignore**: unignore
    - **add_to_whitelist**: add to whitelist
  data_list.[N].status
    string    **Definition**
    Vulnerability status.
    **Range**
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
  data_list.[N].app_name
    string    **Definition**
    Software name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_version
    string    **Definition**
    Software version.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_path
    string    **Definition**
    Software path.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].remark
    string    **Definition**
    Remarks.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].image_digest
    string    **Definition**
    Image identifier.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 0 to 512 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "app_name": "async-http-client",
      "app_path": "/usr/local/bin/mysqld",
      "app_version": "1.7.17",
      "handle_time": 1736473343218,
      "handle_type": "ignore",
      "image_digest": "xxx",
      "image_id": "123456",
      "image_name": "image",
      "image_version": "xxx",
      "remark": "One application vulnerability has been fixed.",
      "status": "vul_status_unfix",
      "user_name": "scc_hss_g00840938_01"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
