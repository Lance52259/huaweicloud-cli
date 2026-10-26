# ModifyInstanceMaintenanceWindow

This API is used to set the maintenance period of a specified instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/maintenance-window`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
    To obtain the value, call the API for querying instances and details.
    If no instance is available, call the API for creating an instance to create one.
  --start_time
    required    string    body    Start time.
    The value must be a valid UTC time exactly on the hour in the HH:MM format.
    By default, the end time is four hours later than the start time.
```

## Examples

```bash
hcloud GaussDBforNoSQL ModifyInstanceMaintenanceWindow --cli-profile=profileName --project_id=value --instance_id=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
