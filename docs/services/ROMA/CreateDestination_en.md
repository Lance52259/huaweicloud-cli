# CreateDestination

This API is used to create a destination of a rule.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/destinations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --rule_id
    required    string    path    Rule ID.
  --destination_type
    required    integer    body    Destination type. The options are as follows: 0: The destination is MQS in the ROMA instance. 7: The destination is a device.
  --topic
    required    string    body    Topic of the data source at the destination. Obtain the existing topic from the MQS service.
  --app_id
    optional    string    body    Application ID. If destination_type is 0, the application ID of the peer end must be specified.
  --destination_name
    optional    string    body    Data source name at the destination.
  --mqs_sasl_ssl
    optional    boolean    body    Whether the SASL field in the MQS data source at the destination needs to support SSL encryption.
  --password
    optional    string    body    Password for accessing the data source at the destination.
  --server
    optional    string    body    Connection address of the data source at the destination.
  --tag
    optional    string    body    Tag of the data source at the destination.
  --token
    optional    string    body    Token of the data source at the destination.
  --user_name
    optional    string    body    Username for accessing the data source at the destination.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateDestination --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateDestination --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "string",
    "destination_name": "string",
    "destination_type": 0,
    "mqs_sasl_ssl": true,
    "password": "string",
    "server": "string",
    "tag": "string",
    "token": "string",
    "topic": "string",
    "user_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateDestination --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    Application ID. If destination_type is 0, the application ID of the peer end must be specified.
  destination_id
    integer    Data source ID at the destination.
  destination_name
    string    Data source name at the destination.
  destination_type
    integer    Destination type. The options are as follows: 0: The destination is MQS in the ROMA instance. 7: The destination is a device.
  mqs_sasl_ssl
    boolean    Whether the SASL field in the MQS data source at the destination needs to support SSL encryption.
  password
    string    Password for accessing the data source at the destination.
  server
    string    Data source at the destination.
  tag
    string    Tag of the data source at the destination.
  token
    string    Token of the data source at the destination.
  topic
    string    Topic of the data source at the destination.
  user_name
    string    Username for accessing the data source at the destination.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": null,
  "destination_id": 27678,
  "destination_name": null,
  "destination_type": 7,
  "mqs_sasl_ssl": "false",
  "password": null,
  "server": "server",
  "tag": "device",
  "token": "token",
  "topic": "8si8ST122893/in/214",
  "user_name": null
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-ruledest.save]. Parameter is [rule_oid]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID ff38023c-0854-4779-847d-72528e1f5da5 is correct.",
  "requestId": "72b07918-f6a2-4721-81bf-f3fd5486025e-1619663576836-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
