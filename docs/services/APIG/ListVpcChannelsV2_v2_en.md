# ListVpcChannelsV2

This API is used to query the VPC channels under a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --dict_code
    optional    string    query    Dictionary code of the VPC channel.
    
    The value can contain letters, digits, hyphens (-), underscores (_), and periods (.).
    
    This parameter is currently not supported.
  --id
    optional    string    query    VPC channel ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --member_group_id
    optional    string    query    Backend server group ID.
  --member_group_name
    optional    string    query    Backend server group name.
  --member_host
    optional    string    query    Backend service address. By default, exact match is used. Fuzzy match is not supported.
  --member_port
    optional    integer    query    Backend server port.
  --name
    optional    string    query    VPC channel name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. Separate multiple parameter names with commas (,).
    
    Currently, name and member_group_name are supported.
  --vpc_channel_type
    optional    string    query    VPC channel type.
    - builtin: server type
    - microservice: microservice type
    - reference: reference load balance channel
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListVpcChannelsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListVpcChannelsV2/v2 --skeleton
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
    "dict_code": "value",
    "id": "value",
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "member_host": "value",
    "member_port": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "vpc_channel_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListVpcChannelsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  vpc_channels.[N]
    array<string>    VPC channel list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 2,
  "total": 2,
  "vpc_channels": [
    {
      "balance_strategy": 1,
      "create_time": "2020-07-23T07:24:33Z",
      "dict_code": "",
      "id": "105c6902457144a4820dff8b1ad63331",
      "member_groups": [],
      "member_type": "ip",
      "microservice_info": {
        "cce_info": {
          "app_name": "",
          "cluster_id": "",
          "cluster_name": "",
          "namespace": "",
          "workload_type": ""
        },
        "create_time": "",
        "cse_info": {
          "cse_app_id": "",
          "engine_id": "",
          "engine_name": "",
          "register_address": "",
          "service_id": "",
          "service_name": ""
        },
        "id": "",
        "instance_id": "",
        "service_type": "",
        "update_time": ""
      },
      "name": "channel 1",
      "port": 8080,
      "status": 1,
      "type": 2
    },
    {
      "balance_strategy": 2,
      "create_time": "2020-07-23T07:11:57Z",
      "dict_code": "",
      "id": "56a7d7358e1b42459c9d730d65b14e59",
      "member_groups": [],
      "member_type": "ip",
      "microservice_info": {
        "cce_info": {
          "app_name": "testapp",
          "cluster_id": "ab1485b4f91b45abbcd560be591f7309",
          "cluster_name": "cce-test",
          "namespace": "default",
          "workload_type": "deployment"
        },
        "create_time": "2020-07-23T07:11:57.244829604Z",
        "cse_info": {
          "cse_app_id": "",
          "engine_id": "",
          "engine_name": "",
          "register_address": "",
          "service_id": "",
          "service_name": ""
        },
        "id": "9483afa235be45158a70c19ab817ac65",
        "instance_id": "eddc4d25480b4cd6b512f270a1b8b341",
        "service_type": "CCE",
        "update_time": "2020-07-23T07:11:57.244829604Z"
      },
      "name": "channel 2",
      "port": 8088,
      "status": 1,
      "type": 3
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
