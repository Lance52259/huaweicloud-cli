# ListHosts

This interface is used to query the list of hosts in a specified host cluster based on the host cluster ID. This interface will no longer be maintained after September 30, 2024. You are advised to use the ListNewHosts interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/host-groups/{{group_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
  --as_proxy
    optional    boolean    query    Indicates whether the host is an agent host.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 1000.
  --name
    optional    string    query    Host name, which can contain letters, digits, hyphens (-), underscores (_), and periods (.).
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --sort_dir
    optional    string    query    Sorting mode. The default value is DESC. DESC: descending order. ASC: ascending order
  --sort_key
    optional    string    query    Sorting field. The value can be AS_PROXY|HOST_NAME|OS|OWNER_NAME|as_proxy|host_name|os|owner_name|nickName. If this parameter is left blank, the default value as_proxy is used.
  --with_auth
    optional    boolean    query    Indicates whether the returned result is encrypted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListHosts --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "with_auth": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of hosts
  group_name
    string    Host cluster name.
  hosts.[N]
    array<string>    Host details
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_name": "test",
  "hosts": [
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
      "group_id": "ab7647b0863c4e969c8949d38d591339",
      "group_name": null,
      "host_id": "2cc913cc9a494f09b7320801ebacad02",
      "host_name": "100.101.28.203",
      "install_icagent": false,
      "ip": "100.101.28.203",
      "lastest_connection_time": "2021-04-15 11:02:00",
      "nick_name": "A-B side account",
      "os": "linux",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_add_host": true,
        "can_connection_test": true,
        "can_delete": true,
        "can_edit": true,
        "can_view": true
      },
      "port": 22,
      "project_id": "6039d4480efc4dddb178abff98719913",
      "project_name": null,
      "proxy_host": null,
      "proxy_host_id": null,
      "update_time": "2021-04-21 15:04:24",
      "updator_id": "6baa7454109d47c192f22078fe6cda20",
      "updator_name": "devcloud_devcloud_l00490255_01"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
