# BatchCreateOrDeleteInstanceTags

This API is used to add tags to a gateway or delete the tags of a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/instance-tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --action
    required    string    body    Operation: create and delete.
  --tags.[N].key
    optional    string    body    Key.
    
    Include UTF-8 letters, digits, spaces, or special characters (_.:=+-@).
    
    Do not start with \_sys\_ because it is a system label.
  --tags.[N].value
    optional    string    body    Value.
    
    You can enter letters, digits, and spaces or other special characters (_.:/=+-@) in UTF-8 format.
```

## Examples

1. Run `hcloud APIG BatchCreateOrDeleteInstanceTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG BatchCreateOrDeleteInstanceTags/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG BatchCreateOrDeleteInstanceTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
