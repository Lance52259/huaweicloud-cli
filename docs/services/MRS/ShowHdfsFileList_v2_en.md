# ShowHdfsFileList

This API is used to obtain the list of files from a specified directory in an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --path
    required    string    query    File directory. For example, to access the **/tmp/test** directory, the value must be a directory. The URI is as follows:
    
    /v2/{project_id}/clusters/{cluster_id}/files?path=%2Ftmp%2Ftest
    
    A single-level directory must comply with the following rules:
    - The directory cannot be left blank.
    - The value cannot start or end with a period (.).
    - The value cannot contain the following characters: :*?"<>|\;&,'`!{}[]$%+
    - The value cannot exceed 255 characters.
  --limit
    optional    string    query    Pagination parameter, indicating the maximum number of records on a page. The default value is 100 and the maximum value is 1000.
  --offset
    optional    string    query    Pagination parameter. The file list is queried from the offset. The default value is 1.
  --order
    optional    string    query    List sorting mode. The value can be **desc** (descending order) or **asc** (ascending order). The default value is **asc**.
  --sort_key
    optional    string    query    The list is sorted by this attribute. The default value is **path_suffix**.
    - path_suffix: sorting by file or directory name
    - length: sorting by file size
    - modification_time: sorting by modification time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ShowHdfsFileList/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ShowHdfsFileList/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "order": "value",
    "path": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ShowHdfsFileList/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  files.[N].access_time
    integer    File access time.
  files.[N].block_size
    integer    Block size.
  files.[N].children_num
    integer    Number of files in the directory.
  files.[N].group
    string    File owner group.
  files.[N].length
    integer    File length.
  files.[N].modification_time
    integer    File modification time.
  files.[N].owner
    string    File owner.
  files.[N].path_suffix
    string    File name extension in the current directory. For example, if you obtain the **/tmp/test** file in the **/tmp** directory, the value of **path_suffix** is **test**.
  files.[N].permission
    string    Permission information.
  files.[N].replication
    integer    Number of replicas.
  files.[N].type
    string    File type.
    - FILE: file
    - DIRECTORY: directory
  total_count
    integer    Total number of files, which is irrelevant to pagination.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "files": [
    {
      "access_time": 0,
      "block_size": 0,
      "children_num": 0,
      "group": "hadoop",
      "length": 0,
      "modification_time": 1587179516623,
      "owner": "hdfs",
      "path_suffix": "app-logs",
      "permission": 777,
      "replication": 0,
      "type": "DIRECTORY"
    },
    {
      "access_time": 1587267212761,
      "block_size": 134217728,
      "children_num": 0,
      "group": "hadoop",
      "length": 23666188,
      "modification_time": 1587222156003,
      "owner": "root",
      "path_suffix": "data-m-00000",
      "permission": "644",
      "replication": 3,
      "type": "FILE"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
