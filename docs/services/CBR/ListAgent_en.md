# ListAgent

This API is used to query the client list.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    optional    array<string>    query    Client ID
  --limit
    optional    string    query    Number of records displayed on each page
  --offset
    optional    integer    query    Query offset, which is a positive integer
  --status
    optional    string    query    Status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_id": [
      "value1"
    ],
    "limit": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agents.[N].created_at
    string    Time when the Agent was installed
  agents.[N].updated_at
    string    Time when the Agent was updated
  agents.[N].agent_id
    string    Agent ID
  agents.[N].agent_version
    string    Agent version
  agents.[N].agent_type
    string    Agent type
  agents.[N].host_name
    string    Name of the host where the Agent is installed
  agents.[N].host_nickname
    string    Host alias
  agents.[N].host_ip
    string    Host IP address
  agents.[N].host_os
    string    Host OS
  agents.[N].status
    string    Agent status
  agents.[N].last_active_time
    string    Time when the Agent was last activated
  agents.[N].paths.[N].id
    string    Path ID
  agents.[N].paths.[N].status
    string    Path status, which can either be **available** or **remove**
  agents.[N].paths.[N].agent_id
    string    ID of the Agent to which the path belongs
  agents.[N].paths.[N].dir_path
    string    Path details
  agents.[N].paths.[N].exclude_paths
    string    List of excluded directories. Use commas (,) to separate multiple paths.
  count
    integer    Client quantity
  limit
    integer    Number of records displayed on each page
  offset
    integer    Offset where the query starts
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agents": [
    {
      "agent_id": "489654f2-363b-4ebf-966a-bdf079d97114",
      "created_at": "2022-01-30T09:28:09.334153",
      "host_ip": "18.9.158.36",
      "host_name": "eBackup",
      "last_active_time": "2022-01-30T09:28:08.959908",
      "paths": null,
      "status": "normal",
      "updated_at": null
    },
    {
      "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
      "created_at": "2022-01-14T06:47:17.524133",
      "host_ip": "10.10.0.1",
      "host_name": "ecs-00001",
      "last_active_time": "2022-01-28T05:01:32.000000",
      "paths": [
        {
          "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
          "dir_path": "/home/hcp",
          "id": "6c3d1ed6-b7d7-4e27-94ee-321431e84c5c",
          "status": "available"
        },
        {
          "agent_id": "fb711278-e872-4224-b442-8dafc36a543d",
          "dir_path": "/opt/workspace",
          "id": "e2af0fdd-9644-4db8-986e-5a6a2395c390",
          "status": "available"
        }
      ],
      "status": "normal",
      "updated_at": "2022-01-28T05:01:32.738510"
    }
  ],
  "count": 2,
  "limit": 1000,
  "offset": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
