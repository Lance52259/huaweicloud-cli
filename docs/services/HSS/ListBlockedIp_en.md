# ListBlockedIp

This API is used to query the list of blocked IP addresses.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/blocked-ip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --host_name
    optional    string    query    Server name
  --intercept_status
    optional    string    query    **Definition**
    Blocking status.
    **Constraints**
    N/A
    **Range**
      - **intercepted**: blocked
      - **canceled**: unblocked
      - **cancelling**: waiting to be unblocked
    
    **Default Value**
    N/A
  --last_days
    optional    integer    query    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --src_ip
    optional    string    query    Attack source IP address
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListBlockedIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBlockedIp --skeleton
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
    "host_name": "value",
    "intercept_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "src_ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListBlockedIp --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].src_ip
    string    Attack source IP address
  data_list.[N].login_type
    string    **Definition**
    Sign-in method
    **Constraints**
    N/A
    **Range**
    - **mysql**
    - **rdp**
    - **ssh**
    - **vsftp**
    
    **Default Value**
    N/A
  data_list.[N].intercept_num
    integer    Blocks
  data_list.[N].intercept_status
    string    **Definition**
    Blocking status.
    **Constraints**
    N/A
    **Range**
      - **intercepted**: blocked
      - **canceled**: unblocked
      - **cancelling**: waiting to be unblocked
    
    **Default Value**
    N/A
  data_list.[N].block_time
    integer    Interception start time, in milliseconds.
  data_list.[N].latest_time
    integer    Latest interception time, in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "block_time": 1698715135407,
      "host_id": "1c62fe52-0c84-4ee4-8dba-d892c5ad0ab0",
      "host_name": "dfx-a00607964-0011",
      "intercept_num": 230,
      "intercept_status": "canceled",
      "latest_time": 1698715296786,
      "login_type": "ssh",
      "src_ip": "100.85.239.180"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
