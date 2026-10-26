# ListLoginRecordsNew

Queries login information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connections/desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --computer_name
    optional    string    query    Computer name, which is included in the OS information.
  --domain
    optional    string    query    Domain name filter criteria, which is used to filter user connection records by domain name.
  --end_time
    optional    string    query    End time of the query. If this parameter is specified, all login records before the specified time are returned. An example format is 2016-08-20T21:11Z. If the start time is not empty, the end time is mandatory.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Number of returned login records for pagination query. The value ranges from 0 to 1,000. The default value is **20**.
  --max_network_rtt
    optional    integer    query    Queries the maximum E2E latency.
  --min_network_rtt
    optional    integer    query    Queries the minimum E2E latency.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --public_ip
    optional    string    query    Egress IP address of the terminal.
  --start_time
    optional    string    query    Start time of the query. If this parameter is specified, all login records after the specified time are returned. An example format is 2016-08-20T21:11Z. If the end time is not empty, the start time is mandatory.
  --terminal_type
    optional    string    query    System type of the terminal used to log in to the desktop. Currently, the value can be WI (Workspace client).
  --user_name
    optional    string    query    Username for logging in to the desktop.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListLoginRecordsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListLoginRecordsNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "domain": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "max_network_rtt": 1,
    "min_network_rtt": 1,
    "offset": 1,
    "public_ip": "value",
    "start_time": "value",
    "terminal_type": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListLoginRecordsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of user login records.
  records.[N].tenantId
    string    Tenant ID, which is not displayed externally.
  records.[N].sid
    string    Desktop SID.
  records.[N].transaction_id
    string    Transaction ID.
  records.[N].computer_name
    string    Desktop name.
  records.[N].user_name
    string    Username.
  records.[N].terminal_mac
    string    MAC address of the terminal.
  records.[N].terminal_name
    string    Terminal name.
  records.[N].terminal_ip
    string    Terminal IP address.
  records.[N].client_version
    string    AccessClient version.
  records.[N].terminal_type
    string    Terminal OS type.
  records.[N].agent_version
    string    AccessAgent version.
  records.[N].desktop_ip
    string    Desktop IP address.
  records.[N].connection_start_time
    string    Connection start time.
  records.[N].connection_setup_time
    string    Connection setup time.
  records.[N].connection_end_time
    string    Connection end time.
  records.[N].is_reconnect
    boolean    Whether to reconnect.
  records.[N].connection_failure_reason
    string    Connection failure cause.
  records.[N].network_rtt
    integer    Network latency (ms).
  records.[N].e2e_rtt
    integer    E2E latency (ms).
  records.[N].source_ip
    string    Source IP address of the client
  records.[N].public_ip
    string    Outbound IP address of the client
  records.[N].enterprise_project_id
    string    Enterprise project ID.
  records.[N].desktop_id
    string    Desktop ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "agent_version": "1.8.00005.10546",
      "client_version": "1.8.00005",
      "computer_name": "JY011",
      "connection_end_time": "2020-04-24T03:36:43Z",
      "connection_setup_time": "2020-04-24T03:02:49Z",
      "connection_start_time": "2020-04-24T03:02:47Z",
      "desktop_ip": "172.16.148.250",
      "is_reconnect": false,
      "public_ip": "0.0.0.0",
      "terminal_ip": "8.5.60.58",
      "terminal_mac": "00-ac-9c-c7-9a-df",
      "terminal_name": "DESKTOP-EG0P3TR",
      "terminal_type": "Windows 10",
      "user_name": "jy01@local.com"
    },
    {
      "agent_version": "1.8.00005.10546",
      "client_version": "1.8.00005",
      "computer_name": "JY011",
      "connection_end_time": "2020-04-23T22:45:00Z",
      "connection_setup_time": "2020-04-23T08:58:05Z",
      "connection_start_time": "2020-04-23T08:58:02Z",
      "desktop_ip": "172.16.148.250",
      "is_reconnect": false,
      "public_ip": "0.0.0.0",
      "terminal_ip": "8.5.60.58",
      "terminal_mac": "00-ac-9c-c7-9a-df",
      "terminal_name": "DESKTOP-EG0P3TR",
      "terminal_type": "Windows 10",
      "user_name": "jy01@local.com"
    }
  ],
  "total_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
