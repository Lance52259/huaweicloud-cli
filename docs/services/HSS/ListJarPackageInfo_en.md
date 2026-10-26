# ListJarPackageInfo

This API is used to query the middleware information of a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/{{host_id}}/jar-package`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --file_name
    optional    string    query    **Definition**
    File name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListJarPackageInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListJarPackageInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "file_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListJarPackageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].file_name
    string    **Definition**
    Middleware
    **Range**
    Length: 1 to 256 characters
  data_list.[N].file_type
    string    **Definition**
    Middleware type.
    **Range**
    - **jar**: JAR package
    - **python**: Python software package
    - **npm**: npm software package
  data_list.[N].catalogue
    string    **Definition**
    Category.
    **Range**
    - **util**: default category
  data_list.[N].version
    string    **Definition**
    Middleware version
    **Range**
    Length: 1 to 512 characters
  data_list.[N].path
    string    **Definition**
    Middleware path
    **Range**
    Length: 1 to 512 characters
  data_list.[N].mode
    string    **Definition**
    Middleware file permission
    **Range**
    Length: 1 to 32 characters
  data_list.[N].uid
    integer    **Definition**
    uid
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].hash
    string    **Definition**
    Middleware file hash
    **Range**
    Length: 1 to 64 characters
  data_list.[N].pid
    integer    **Definition**
    Middleware process ID
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].proc_path
    string    **Definition**
    Middleware process path
    **Range**
    Length: 1 to 1024 characters
  data_list.[N].record_time
    integer    **Definition**
    Middleware scan time
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    Length: 1 to 128 characters
  data_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    Length: 1 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "catalogue": "util",
      "container_id": "ce794b8a6-xxxx-xxxx-xxxxx-36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "file_name": "bootstrap.jar",
      "file_type": "jar",
      "hash": "bbdfc642f533b2e3ef411836ae1a54c7399ce8dc4f016fb9b687b367b4953087",
      "mode": "-rw-r--r--",
      "path": "/opt/atlassian/confluence/bin/bootstrap.jar",
      "pid": 11425,
      "proc_path": "/opt/atlassian/confluence/jre/bin/java",
      "record_time": 1758258950868,
      "uid": 0,
      "version": "9.0.73"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
