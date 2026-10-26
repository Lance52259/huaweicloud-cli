# ListNewHosts

Query host list by host cluster ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/resources/host-groups/{{group_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Project ID
  --as_proxy
    optional    boolean    query    Indicates whether the host is an agent host.
  --environment_id
    optional    string    query    Environment ID.
  --key_field
    optional    string    query    Host name
  --page_index
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records displayed on each page. The default value is 10.
  --sort_dir
    optional    string    query    Sorting mode. The options are DESC and ASC. The default value is DESC.
  --sort_key
    optional    string    query    Sorting field: nickName|NAME|OWNER_NAME|CREATE_TIME|name|owner_name|create_time. If this parameter is not transferred, the default sorting is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListNewHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListNewHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "as_proxy": true,
    "environment_id": "value",
    "key_field": "value",
    "page_index": 1,
    "page_size": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListNewHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of hosts
  status
    string    Request success or failure status
  result.[N].uuid
    string    Host ID
  result.[N].ip
    string    Host IP address
  result.[N].os
    string    Host Operating System
  result.[N].port
    integer    SSH port
  result.[N].authorization.username
    string    User name. The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  result.[N].authorization.password
    string    Password. When the authentication type is 0, the password is mandatory.
  result.[N].authorization.private_key
    string    Key. When the authentication type is 1, the key is mandatory.
  result.[N].authorization.trusted_type
    integer    Authentication type. The value 0 indicates password authentication, and the value 1 indicates key authentication.
  result.[N].permission.can_view
    boolean    Indicates whether the user has the view permission.
  result.[N].permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.[N].permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.[N].permission.can_add_host
    boolean    Indicates whether the user has the permission to add hosts
  result.[N].permission.can_copy
    boolean    Indicates whether the user has the permission to copy hosts
  result.[N].host_name
    string    Host name
  result.[N].as_proxy
    boolean    Indicates whether the host is an agent host.
  result.[N].group_id
    string    Host cluster ID
  result.[N].proxy_host_id
    string    Proxy host ID
  result.[N].owner_id
    string    Owner ID
  result.[N].owner_name
    string    Owner name
  result.[N].connection_status
    string    Connection status
  result.[N].create_time
    string    Created time
  result.[N].lastest_connection_time
    string    Latest connection time
  result.[N].connection_result
    string    Connection result
  result.[N].nick_name
    string    Creator name
  result.[N].import_status
    string    Import status
  result.[N].env_count
    integer    Number of Associated Environments
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "as_proxy": false,
      "authorization": {
        "password": null,
        "private_key": null,
        "trusted_type": 0,
        "username": "root"
      },
      "connection_result": "Connection succeeded",
      "connection_status": "success",
      "create_time": "2021-04-15 11:01:51",
      "env_count": 1,
      "group_id": "ab7647b0863c4e969c8949d38d591339",
      "host_name": "100.101.28.203",
      "import_status": null,
      "ip": "100.101.28.203",
      "lastest_connection_time": "2021-04-15 11:02:00",
      "nick_name": "A-B side account",
      "os": "linux",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_add_host": true,
        "can_copy": true,
        "can_delete": true,
        "can_edit": true,
        "can_view": true
      },
      "port": 22,
      "proxy_host": null,
      "proxy_host_id": "",
      "uuid": "2cc913cc9a494f09b7320801ebacad02"
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
