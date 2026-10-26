# ListEnvironmentHosts

This API is used to query a host list in an environment.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{application_id}}/environments/{{environment_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --as_proxy
    optional    boolean    query    Proxy or not. true: Proxy.
  --key_field
    optional    string    query    Fuzzy search by host name and IP address
  --page_index
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records on each page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListEnvironmentHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListEnvironmentHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "environment_id": "value"
  },
  "query": {
    "as_proxy": true,
    "key_field": "value",
    "page_index": 1,
    "page_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListEnvironmentHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  total
    integer    Total quantity
  result.[N].host_id
    string    Host ID
  result.[N].ip
    string    Host IP address, for example, 161.17.101.12.
  result.[N].port
    integer    SSH Port number, for example, 22.
  result.[N].permission.can_delete
    boolean    Whether you have the delete permission
  result.[N].permission.can_deploy
    boolean    Whether you have the deploy permission
  result.[N].permission.can_edit
    boolean    Whether you have the edit permission
  result.[N].permission.can_manage
    boolean    Whether you have the manage permission
  result.[N].permission.can_view
    boolean    Whether you have the view permission
  result.[N].group_id
    string    Host cluster ID
  result.[N].host_name
    string    Host name
  result.[N].as_proxy
    boolean    Proxy or not
  result.[N].proxy_host_id
    string    Proxy host ID
  result.[N].proxy_host_name
    string    Proxy host name
  result.[N].owner_id
    string    Host owner ID
  result.[N].owner_name
    string    Host owner name
  result.[N].connection_status
    string    Connection status
  result.[N].lastest_connection_time
    string    Last connection time
  result.[N].connection_result
    string    Connectivity verification result
  result.[N].nick_name
    string    Creator alias
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "as_proxy": false,
      "connection_result": "Connection failed",
      "connection_status": "failed",
      "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
      "host_id": "13c208e61c9541ab9895f450fd1cbf7c",
      "host_name": "test",
      "ip": "100.85.172.31",
      "lastest_connection_time": "2024-05-31 14:47:52",
      "nick_name": "devcloud_devcloud_l00490255_01",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_delete": true,
        "can_deploy": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      },
      "port": 22,
      "proxy_host_id": "",
      "proxy_host_name": null
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
