# UpdateCommand

This API is used to modify a command.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/link/instances/{{instance_id}}/services/{{service_id}}/commands/{{command_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command_id
    required    integer    path    Command ID.
  --instance_id
    required    string    path    Instance ID.
  --service_id
    required    string    path    Service ID.
  --name
    required    string    body    Service command name. The value is a string of 2 to 50 characters containing letters, digits, hyphens (-), and underscores (_).
  --description
    optional    string    body    Service command description, which contains a maximum of 200 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string"
  },
  "path": {
    "command_id": 1,
    "instance_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  command_id
    integer    Command ID.
  command_name
    string    Command name.
  description
    string    Command description.
  service_id
    integer    ID of the service to which the command belongs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commandId": 6398,
  "commandName": "command",
  "description": "command",
  "serviceId": 10190
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-services.updateCommand]. Parameter is [service_id]. Processor is [path].",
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
