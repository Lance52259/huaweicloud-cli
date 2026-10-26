# ListApps

This API is used to query the server list of the software.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    optional    string    query    **Definition**
    Software name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --category
    optional    string    query    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    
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
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    Server IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --install_dir
    optional    string    query    **Definition**
    Installation directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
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
  --part_match
    optional    boolean    query    **Definition**
    Whether fuzzy match is used.
    **Constraints**
    Boolean type.
    **Range**
    N/A
    **Default Value**
    N/A
  --version
    optional    string    query    **Definition**
    Software version.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListApps --skeleton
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
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "install_dir": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true,
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].agent_id
    string    **Definition**
    agent ID
    **Range**
    N/A
  data_list.[N].host_id
    string    **Definition**
    Server IDs.
    **Range**
    N/A
  data_list.[N].host_name
    string    **Definition**
    Server Name
    **Range**
    N/A
  data_list.[N].host_ip
    string    **Definition**
    Server IP address
    **Range**
    N/A
  data_list.[N].app_name
    string    **Definition**
    Software name.
    **Range**
    N/A
  data_list.[N].version
    string    **Definition**
    Software version
    **Range**
    N/A
  data_list.[N].install_dir
    string    **Definition**
    Software installation path
    **Range**
    N/A
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    N/A
  data_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    N/A
  data_list.[N].recent_scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  data_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "c9bed5397db449ebdfba15e85fcfc36accee125c68954daf5cab0528bab59bd8",
      "app_name": "acl",
      "container_id": "ce794b8a6071f5fd7e4d142dab7b36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "host_id": "55dac7fe-d81b-43bc-a4a7-4710fe673972",
      "host_ip": "192.168.0.126",
      "host_name": "xxxx",
      "install_dir": "test",
      "recent_scan_time": 1668506044147,
      "update_time": 1668150671981,
      "version": "2.2.51-14.eulerosv2r7"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
