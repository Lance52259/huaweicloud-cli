# ListWebFrameworkInfo

This API is used to query the web framework information of a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/{{host_id}}/web-framework`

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

Run `hcloud HSS ListWebFrameworkInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebFrameworkInfo --skeleton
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
hcloud HSS ListWebFrameworkInfo --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].catalogue
    string    **Definition**
    Category.
    **Range**
    Length: 1 to 32 characters
  data_list.[N].name
    string    **Definition**
    Web framework name.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].file_name
    string    **Definition**
    Web framework file name.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].file_type
    string    **Definition**
    Web framework file type.
    **Range**
    Length: 1 to 32 characters
  data_list.[N].version
    string    **Definition**
    Web framework version.
    **Range**
    Length: 1 to 512 characters
  data_list.[N].path
    string    **Definition**
    Web framework file path.
    **Range**
    Length: 1 to 512 characters
  data_list.[N].hash
    string    **Definition**
    Web framework file hash.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].mode
    string    **Definition**
    Web framework file permission.
    **Range**
    Length: 1 to 32 characters
  data_list.[N].pid
    integer    **Definition**
    PID of the web framework process
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].uid
    integer    **Definition**
    UID of the web framework process.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].gid
    integer    **Definition**
    GID of the web framework process
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].proc_path
    string    **Definition**
    Path of the web framework process.
    **Range**
    Length: 1 to 1024 characters
  data_list.[N].record_time
    integer    **Definition**
    Web framework scan time.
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
      "catalogue": "web-framework",
      "container_id": "id",
      "container_name": "name",
      "file_name": "org.springframework_spring-web-5.3.27.jar",
      "file_type": "jar",
      "gid": 0,
      "hash": "61248609e0ef898cc2744bf8d1d80530ab58837b29e8eed233506a99b4f96329",
      "mode": "-rw-r--r--",
      "name": "spring-web",
      "path": "/opt/atlassian/confluence/confluence/WEB-INF/lib/org.springframework_spring-web-5.3.27.jar",
      "pid": 11425,
      "proc_path": "/opt/atlassian/confluence/jre/bin/java",
      "record_time": 1758258950919,
      "uid": 0,
      "version": "5.3.27"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
