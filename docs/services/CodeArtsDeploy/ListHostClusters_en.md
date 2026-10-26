# ListHostClusters

This interface is used to query the host cluster list based on conditions.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/resources/host-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    query    Project ID
  --is_proxy_mode
    optional    integer    query    Indicates whether the host is an agent host.
  --name
    optional    string    query    Name of host cluster
  --os
    optional    string    query    Operating system: windows|linux
  --page_index
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records displayed on each page. The default value is 10.
  --slave_cluster_id
    optional    string    query    Specifies the customized resource pool ID.
  --sort_field
    optional    string    query    Sorting field: nickName|NAME|OWNER_NAME|CREATE_TIME|name|owner_name|create_time. If this parameter is not transferred, the default sorting is used.
  --sort_type
    optional    string    query    Sorting mode. The options are DESC and ASC. The default value is DESC.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListHostClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListHostClusters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "is_proxy_mode": 1,
    "name": "value",
    "os": "value",
    "page_index": 1,
    "page_size": 1,
    "project_id": "value",
    "slave_cluster_id": "value",
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListHostClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  total
    integer    Number of host clusters
  result.[N].id
    string    Host cluster ID
  result.[N].host_count
    integer    The number of hosts in a cluster. A maximum of 200 hosts can be added to a host cluster.
  result.[N].name
    string    Host cluster name
  result.[N].project_id
    string    Project ID
  result.[N].os
    string    Operating system: windows|linux
  result.[N].slave_cluster_id
    string    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
  result.[N].description
    string    Description of host cluster
  result.[N].permission.can_view
    boolean    Indicates whether the user has the view permission.
  result.[N].permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.[N].permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.[N].permission.can_add_host
    boolean    Indicates whether the user has the permission to add hosts
  result.[N].permission.can_manage
    boolean    Indicates whether the user has the management permission.
  result.[N].permission.can_copy
    boolean    Indicates whether the user has the copy permission.
  result.[N].nick_name
    string    Creator name
  result.[N].env_count
    integer    Number of environments
  result.[N].is_proxy_mode
    integer    Indicates whether the host-cluster is proxy mode, 1:true; 0:false
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "description": "11122211",
      "env_count": 1,
      "host_count": 1,
      "id": "ab7647b0863c4e969c8949d38d591339",
      "is_proxy_mode": 1,
      "name": "testwyk",
      "nick_name": "A-B side account",
      "os": "linux",
      "permission": {
        "can_add_host": true,
        "can_copy": true,
        "can_delete": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      },
      "project_id": "6039d4480efc4dddb178abff98719913",
      "slave_cluster_id": ""
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
