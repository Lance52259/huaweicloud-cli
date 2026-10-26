# ListWebSiteInfo

This API is used to query the website information of a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/{{host_id}}/web-site`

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
  --domain
    optional    string    query    **Definition**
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebSiteInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebSiteInfo --skeleton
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
    "domain": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebSiteInfo --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].domain
    string    **Definition**
    Domain name
    **Range**
    Length: 1 to 256 characters
  data_list.[N].app_name
    string    **Definition**
    Software name
    **Range**
    Length: 1 to 256 characters
  data_list.[N].path
    string    **Definition**
    Web directory path
    **Range**
    Length: 1 to 512 characters
  data_list.[N].port
    integer    **Definition**
    External port of the website
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].bind_addr
    string    **Definition**
    IP address bound to the website
    **Range**
    Length: 1 to 512 characters
  data_list.[N].url_path
    string    **Definition**
    Website URL
    **Range**
    Length: 1 to 128 characters
  data_list.[N].uid
    integer    **Definition**
    UID of the website process.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].gid
    integer    **Definition**
    GID of the web site process.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].mode
    string    **Definition**
    Website file permission
    **Range**
    Length: 1 to 32 characters
  data_list.[N].pid
    integer    **Definition**
    Website process PID
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].proc_path
    string    **Definition**
    Website process path
    **Range**
    Length: 1 to 1024 characters
  data_list.[N].is_https
    boolean    **Definition**
    Whether the website uses HTTPS.
    **Range**
    - **true**: yes.
    - **false**: no.
  data_list.[N].cert_issuer
    string    **Definition**
    SSL certificate issuer of the website
    **Range**
    Length: 0 to 256 characters
  data_list.[N].cert_user
    string    **Definition**
    User of the SSL certificate of the website
    **Range**
    Length: 0 to 256 characters
  data_list.[N].cert_issue_time
    string    **Definition**
    Time when the SSL certificate of the website is issued
    **Range**
    Length: 0 to 32 characters
  data_list.[N].cert_expired_time
    string    **Definition**
    Expiration date of the SSL certificate of the website.
    **Range**
    Length: 0 to 32 characters
  data_list.[N].record_time
    integer    **Definition**
    Web framework scan time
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
      "app_name": "tomcat",
      "bind_addr": "0.0.0.0",
      "domain": "localhost",
      "gid": 0,
      "is_https": false,
      "mode": "drwxr-x---",
      "path": "/usr/local/tomcat/tomcat-9.0.95-1/webapps",
      "pid": 4155229,
      "port": 8080,
      "proc_path": "/opt/jdk1.8.0_421/bin/java",
      "record_time": 1758241341934,
      "uid": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
