# CreateProjectVpcChannelSyncs

Synchronize VPC channels to multiple instances. Note: This parameter is available only when vpc_name_modifiable is set to off.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/vpc-channels/syncs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --force_sync
    optional    boolean    body    Indicates whether to forcibly synchronize data. By default, the data is not forcibly synchronized.
  --instance_ids.[N]
    optional    array<string>    body    List of newly associated instances.
  --vpc_channel_id
    optional    string    body    VPC channel ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateProjectVpcChannelSyncs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateProjectVpcChannelSyncs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "force_sync": false,
    "instance_ids": [
      {}
    ],
    "vpc_channel_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateProjectVpcChannelSyncs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  project_vpc_channels.[N]
    array<string>    List of project VPC channels.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "project_vpc_channels": [
    {
      "balance_strategy": 1,
      "instance_id": "eea73cde015940908ae0117d67bf7330",
      "instance_name": "test1",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    },
    {
      "balance_strategy": 1,
      "instance_id": "ddd73cde017890908ae0117d67bf7330",
      "instance_name": "test2",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:id. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
