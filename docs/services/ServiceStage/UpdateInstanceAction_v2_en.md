# UpdateInstanceAction

This API is used to query the operations performed on a component instance.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
  --instance_id
    required    string    path    Component instance ID.
  --action
    required    string    body    Operation. Value: start, stop, restart, scale, or rollback.
  --parameters.hosts.[N]
    optional    array<string>    body    ECS ID list. This parameter specifies the ECS deployed during VM scaling.
  --parameters.replica
    optional    integer    body    Number of instances, which is provided when action is set to scale.
  --parameters.version
    optional    string    body    Version number, which is provided when action is set to rollback and can be obtained using the snapshot query API.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage UpdateInstanceAction/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "start",
    "parameters": {
      "hosts": [
        {}
      ],
      "replica": 0,
      "version": "string"
    }
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
