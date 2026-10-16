# ApplyOpenapiStack

Apply for an instance in the northbound invoking scenario. Services that include user input components in the request operation are not supported.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vapp/v3.0/instances`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --count
    optional    integer    body    Specifies the number of instances to be applied for. The default value is 1, and the maximum value is 10.
  --description
    optional    string    body    Description. The value contains a maximum of 1024 characters.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. The value contains a maximum of 256 characters. If this parameter is not transferred, the default value is used.
  --name
    optional    string    body    Stack name. Enter up to 248 characters starting with a letter. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. It must start with a letter.
  --params
    optional    string    body    Instance parameter information in JSON format. The maximum length is 3 MB.
  --project_id
    optional    string    body    Resource space ID. The ID can contain a maximum of 36 characters.
  --region_id
    optional    string    body    Region ID. The ID can contain a maximum of 64 characters.
  --service_type
    optional    string    body    Service type. The ID can contain a maximum of 36 characters.
  --start_index
    optional    string    body    Start index. This parameter is not required when the number of instances to be applied for is 1. This parameter is mandatory when the number of instances to be applied is greater than 1. The value is a 4-digit number ranging from 0000 to 9999. Example: 0001.
```

## Examples

1. Run `hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "count": 1,
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "params": "value",
    "project_id": "value",
    "region_id": "value",
    "service_type": "value",
    "start_index": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ApplyOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## Common Error Codes

No built-in error code data for this service.
