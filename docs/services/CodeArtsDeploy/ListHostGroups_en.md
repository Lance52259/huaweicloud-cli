# ListHostGroups

This interface is used to query the host cluster list based on conditions. This interface will no longer be maintained after September 30, 2024. You are advised to use the ListHostClusters interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/host-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    query    Project ID.
  --region_name
    required    string    query    Specifies the site information.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 1000.
  --name
    optional    string    query    Host cluster Name
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --os
    optional    string    query    Operating system: windows|linux
  --sort_dir
    optional    string    query    Sorting mode. The options are DESC and ASC. The default value is DESC.
  --sort_key
    optional    string    query    Sorting field: nickName|NAME|OWNER_NAME|CREATE_TIME|name|owner_name|create_time. If this parameter is not transferred, the default sorting is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListHostGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListHostGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "os": "value",
    "project_id": "value",
    "region_name": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListHostGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of host clusters
  host_groups.[N].group_id
    string    Specifies the host cluster ID.
  host_groups.[N].created_time
    string    Creat time.
  host_groups.[N].updated_time
    string    Time when the gateway response was last modified.
  host_groups.[N].host_count
    integer    Specifies the number of hosts in a host cluster. A maximum of 200 hosts can be added to a host cluster.
  host_groups.[N].project_name
    string    Project name.
  host_groups.[N].name
    string    Host Cluster Name.
  host_groups.[N].region_name
    string    Specifies the site information.
  host_groups.[N].project_id
    string    Project ID.
  host_groups.[N].os
    string    Operating system: windows|linux
  host_groups.[N].auto_connection_test_switch
    integer    The automatic test function has been removed. This field is invalid.
  host_groups.[N].slave_cluster_id
    string    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the value is customized, the slave cluster ID is used.
  host_groups.[N].nick_name
    string    Nickname of the user.
  host_groups.[N].created_by.user_id
    string    User ID
  host_groups.[N].created_by.user_name
    string    User Name
  host_groups.[N].updated_by.user_id
    string    User ID
  host_groups.[N].updated_by.user_name
    string    User Name
  host_groups.[N].description
    string    Description
  host_groups.[N].permission.can_view
    boolean    Indicates whether the user has the view permission.
  host_groups.[N].permission.can_edit
    boolean    Permission for Editing Indicator Data Involved or Note
  host_groups.[N].permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  host_groups.[N].permission.can_add_host
    boolean    Whether the user has the permission to add hosts
  host_groups.[N].permission.can_manage
    boolean    Indicates whether the user has the management permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_groups": [
    {
      "auto_connection_test_switch": 0,
      "created_by": {
        "user_id": "6baa7454109d47c192f22078fe6cda20",
        "user_name": "devcloud_devcloud_l00490255_01"
      },
      "created_time": "2021-04-01 17:05:53",
      "description": "11122211",
      "group_id": "ab7647b0863c4e969c8949d38d591339",
      "host_count": 1,
      "name": "testwyk",
      "nick_name": "A-B side account",
      "os": "linux",
      "permission": {
        "can_add_host": true,
        "can_delete": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      },
      "project_id": "6039d4480efc4dddb178abff98719913",
      "project_name": null,
      "region_name": "cn-north-7",
      "slave_cluster_id": "",
      "updated_by": {
        "user_id": "6baa7454109d47c192f22078fe6cda20",
        "user_name": "devcloud_devcloud_l00490255_01"
      },
      "updated_time": "2021-04-21 14:29:14"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
