# ListBackgroundTask

This API is used to query the background task list.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --end_time
    optional    string    query    End time of the query (UTC). Format: yyyyMMddHHmmss, for example, **20200617155959**.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --start_time
    optional    string    query    Query start time (UTC). Format: yyyyMMddHHmmss, for example, **20200609160000**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListBackgroundTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListBackgroundTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListBackgroundTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_count
    string    Number of tasks.
  tasks.[N].id
    string    Background task ID.
  tasks.[N].name
    string    Background task name. The options are as follows:
    
     **ChangeInstanceSpec**: modifying specifications
    
     **BindEip**: enabling public access
    
     **UnBindEip**: disabling public access
    
     **AddReplica**: adding replicas
    
     **DelReplica**: deleting replicas
    
     **AddWhitelist**: configuring an IP whitelist
    
     **UpdatePort**: changing the port
    
     **RemoveIpFromDns**: removing IP addresses
  tasks.[N].details.old_capacity
    string    Capacity before the modification. This parameter has a value only when the specifications are modified.
  tasks.[N].details.new_capacity
    string    Capacity after the modification. This parameter has a value only when the specifications are modified.
  tasks.[N].details.enable_public_ip
    boolean    Whether to enable public access. This parameter has a value only when public access is enabled.
  tasks.[N].details.public_ip_id
    string    ID of the IP address used for public access. This parameter has a value only when public access is enabled.
  tasks.[N].details.public_ip_address
    string    IP address used for public access. This parameter has a value only when public access is enabled.
  tasks.[N].details.enable_ssl
    boolean    Whether to enable SSL. This parameter has a value only when SSL is enabled.
  tasks.[N].details.old_cache_mode
    string    Cache type before the modification. This parameter has a value only when the specifications are modified.
  tasks.[N].details.new_cache_mode
    string    Cache type after the modification. This parameter has a value only when the specifications are modified.
  tasks.[N].user_name
    string    Username.
  tasks.[N].user_id
    string    User ID.
  tasks.[N].params
    string    Task parameters.
  tasks.[N].status
    string    Task status.
  tasks.[N].created_at
    string    Task start time, in the format 2020-06-17T07:38:42.503Z.
  tasks.[N].updated_at
    string    Task end time, in the format 2020-06-17T07:38:42.503Z.
  tasks.[N].enable_show
    boolean    Whether there is detailed task progress
  updated_at
    string    Task end time, format: 2020-06-17T07:38:42.503Z
  created_at
    string    Task start time, format: 2020-06-17T07:38:42.503Z
  status
    string    Task Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-06-17T08:18:06.597Z",
  "status": "SUCCESS",
  "task_count": 1,
  "tasks": [
    {
      "details": {
        "new_cahce_mode": "single",
        "new_capacity": 0.25,
        "old_cache_mode": "single",
        "old_capacity": 0.125
      },
      "id": "8abf6e1e72c12e7c0172c15b508500aa",
      "name": "ChangeInstanceSpec",
      "user_id": "d53977d1adfb49c5b025ba7d33a13fd7",
      "user_name": "paas_dcs_a00421997_02"
    }
  ],
  "updated_at": "2020-06-17T08:18:10.106Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
