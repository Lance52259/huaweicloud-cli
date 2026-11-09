# ListDestinations

This API is used to querying destinations.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/destinations`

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
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListDestinations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListDestinations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListDestinations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].app_id
    string    Application ID. If destination_type is 0, the application ID of the peer end must be specified.
  items.[N].destination_id
    integer    Data source ID at the destination.
  items.[N].destination_name
    string    Data source name at the destination.
  items.[N].destination_type
    integer    Destination type. The options are as follows: 0: The destination is MQS in the ROMA instance. 7: The destination is a device.
  items.[N].mqs_sasl_ssl
    boolean    Whether the SASL field in the MQS data source at the destination needs to support SSL encryption.
  items.[N].password
    string    Password for accessing the data source at the destination.
  items.[N].server
    string    Data source at the destination.
  items.[N].tag
    string    Tag of the data source at the destination.
  items.[N].token
    string    Token of the data source at the destination.
  items.[N].topic
    string    Topic of the data source at the destination.
  items.[N].user_name
    string    Username for accessing the data source at the destination.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-ruledest.query]. Parameter is [rule_oid]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "13984193-ca65-4954-9b7f-4b7d680399d6-1619678681445-cnnorth7a-P-romalink-service01"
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
