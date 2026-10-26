# ListWebAppAndServices

This API is used to query the server list of a web service, web application, or database.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/web-app-and-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --catalogue
    required    string    query    **Definition**
    Asset type.
    **Constraints**
    N/A
    **Range**
    - **web_cms**: web application
    - **web_service**: web service
    - **database**: database
    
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
  --host_id
    optional    string    query    **Definition**
    (Optional) Server ID. You can search for a server by ID.
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    (Optional) Server IP address. You can search for a server by IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    (Optional) Server name. You can search for a server by name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --install_dir
    optional    string    query    **Definition**
    Installation directory of the web application, web service, or database. Users can search for the web application, web service, or database based on the installation directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --name
    optional    string    query    **Definition**
    Web application, web service, or database name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --part_match
    optional    boolean    query    **Definition**
    Whether fuzzy match is used. The default value is false.
    **Constraints**
    N/A
    **Range**
    - **true**: fuzzy match
    - **false**: exact match
    
    **Default Value**
    false
  --version
    optional    string    query    **Definition**
    Web application, web service, or database version, which can be searched by version
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebAppAndServices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebAppAndServices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "catalogue": "value",
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "install_dir": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "part_match": true,
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebAppAndServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value:0; maximum value: 300,000
  data_list.[N].catalogue
    string    **Definition**
    Fingerprint types of web applications, web services, and database assets
    **Range**
    It can contain 0 to 64 characters.
  data_list.[N].name
    string    **Definition**
    Asset Fingerprint Name
    **Range**
    It can contain 0 to 64 characters.
  data_list.[N].version
    string    **Definition**
    Asset Fingerprint Version
    **Range**
    It can contain 0 to 64 characters.
  data_list.[N].agent_id
    string    **Definition**
    agent id
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].install_path
    string    **Definition**
    Installation path.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].config_path
    string    **Definition**
    Configuration file path.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].uid
    integer    **Definition**
    uid
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].gid
    integer    **Definition**
    gid
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].mode
    string    **Definition**
    Asset fingerprint file permission.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].ctime
    integer    **Definition**
    Last status change time of an asset fingerprint file.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].mtime
    integer    **Definition**
    Last modification time of an asset fingerprint file.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].atime
    integer    **Definition**
    Last access time of an asset fingerprint file.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].pid
    integer    **Definition**
    pid
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].proc_path
    string    **Definition**
    Asset fingerprint process path
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].record_time
    integer    **Definition**
    Asset fingerprint scan time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].host_id
    string    **Definition**
    Host ID.
    **Range**
    Length: 1 to 64 characters
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_ip
    string    **Definition**
    Server IP address
    **Range**
    The value can contain 1 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "64cdb070d5497fa64b1482ce5d91580006615f20eb373d7377ad6f34015ce49f",
      "atime": 1743392605,
      "catalogue": "database",
      "config_path": "/etc/my.cnf",
      "container_id": "",
      "container_name": "",
      "ctime": 1739346659,
      "gid": 0,
      "host_id": "44ba96ad-91e4-40d7-9f51-34f999755712",
      "host_ip": "192.168.0.77",
      "host_name": "test-lmh-005",
      "install_path": "/usr/sbin",
      "mode": "dr-xr-xr-x",
      "mtime": 1739346659,
      "name": "mysql",
      "pid": 1310,
      "proc_path": "/usr/sbin/mysqld",
      "record_time": 1743972146053,
      "uid": 0,
      "version": "5.7.22"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
