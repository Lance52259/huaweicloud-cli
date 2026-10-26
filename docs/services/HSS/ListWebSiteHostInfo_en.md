# ListWebSiteHostInfo

This API is used to query the list of servers with a specified website.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/host/web-site`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --domain
    required    string    query    **Definition**
    Domain name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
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
  --host_ip
    optional    string    query    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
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
    Whether fuzzy match is used. The default value is false.
    **Constraints**
    N/A
    **Range**
    - **true**: fuzzy match
    - **false**: exact match
    
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebSiteHostInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebSiteHostInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "domain": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebSiteHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10000
  data_list.[N].agent_id
    string    agent_id
  data_list.[N].host_id
    string    Host ID.
  data_list.[N].host_name
    string    Server name
  data_list.[N].host_ip
    string    Server IP address
  data_list.[N].domain
    string    Domain Name
  data_list.[N].app_name
    string    App name
  data_list.[N].path
    string    Path
  data_list.[N].port
    integer    Port
  data_list.[N].bind_addr
    string    IP Address to Be Bound
  data_list.[N].url_path
    string    URL path
  data_list.[N].uid
    integer    User ID
  data_list.[N].gid
    integer    User group ID.
  data_list.[N].mode
    string    File Permissions
  data_list.[N].pid
    integer    Process ID.
  data_list.[N].proc_path
    string    Process path
  data_list.[N].is_https
    boolean    Whether HTTPS is used
  data_list.[N].cert_issuer
    string    SSL certificate issuer
  data_list.[N].cert_user
    string    SSL certificate user
  data_list.[N].cert_issue_time
    string    SSL certificate issue time
  data_list.[N].cert_expired_time
    string    SSL Certificate Expiration Time
  data_list.[N].record_time
    integer    Scanned On
  data_list.[N].container_id
    string    Container ID
  data_list.[N].container_name
    string    Container Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "app_name": "xxx",
      "bind_addr": "xxx",
      "cert_expired_time": "2015-07-16T04:10:52Z",
      "cert_issue_time": "2015-07-16T04:10:52Z",
      "cert_issuer": "xxx",
      "cert_user": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "domain": "xxx",
      "gid": 111,
      "host_id": "xxx",
      "host_ip": "xxx",
      "host_name": "xxx",
      "is_https": true,
      "mode": "xxx",
      "path": "xxx",
      "pid": 12121,
      "port": 3123,
      "proc_path": "xxx",
      "record_time": 111,
      "uid": 111,
      "url_path": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
