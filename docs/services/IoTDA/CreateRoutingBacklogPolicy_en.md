# CreateRoutingBacklogPolicy

This API is used by an application to create a data transfer and stacking policy in the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/routing-rule/backlog-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: Instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --backlog_size
    optional    integer    body    **Parameter description**: Size of stacked data. The value is an integer ranging from 0 to 1073741823, in bytes. The default value is **1073741823** (1 GB). If the value of **backlog_size** is 0, logs are not stacked. If both **backlog_size** and **backlog_time** are configured, the dimension that first reaches the threshold is used.
  --backlog_time
    optional    integer    body    **Parameter description**: Data backlog time. The value is an integer ranging from 0 to 86399, in seconds. The default value is **86399** (one day). If the value of **backlog_time** is 0, messages are not stacked. If both **backlog_size** and **backlog_time** are configured, the dimension that first reaches the threshold is used.
  --description
    optional    string    body    **Parameter description**: Description of a custom data transfer stacking policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --policy_name
    optional    string    body    **Parameter description**: Name of a data transfer stacking policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --scope
    optional    string    body    **Parameter description**: scope of the tenant-level stack policy. Only one tenant-level stack policy can be created and applies to all rules.
    **Options**:
    - **USER**: tenant-level stack policy
  --scope_value
    optional    string    body    **Parameter description**: additional value of the stack policy scope. This parameter is optional when **scope** is set to **USER**.
```

## Examples

1. Run `hcloud IoTDA CreateRoutingBacklogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateRoutingBacklogPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backlog_size": 1,
    "backlog_time": 1,
    "description": "value",
    "policy_name": "value",
    "scope": "value",
    "scope_value": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA CreateRoutingBacklogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  policy_id
    string    **Parameter description**: ID of the data stacking policy. The value of this parameter is unique and is allocated by the platform during data stacking policy creation.
  policy_name
    string    **Parameter description**: Name of a data transfer stacking policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  description
    string    **Parameter description**: Description of a custom data transfer stacking policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  backlog_size
    integer    **Parameter description**: Size of stacked data. The value is an integer ranging from 0 to 1073741823, in bytes. The default value is **1073741823** (1 GB). If the value of **backlog_size** is 0, logs are not stacked. If both **backlog_size** and **backlog_time** are configured, the dimension that first reaches the threshold is used.
  backlog_time
    integer    **Parameter description**: Data backlog time. The value is an integer ranging from 0 to 86399, in seconds. The default value is **86399** (one day). If the value of **backlog_time** is 0, messages are not stacked. If both **backlog_size** and **backlog_time** are configured, the dimension that first reaches the threshold is used.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "backlog_size": 1073741823,
  "backlog_time": 86399,
  "description": "description",
  "policy_id": "adadd5cb-6383-4b5b-a65c-f8c92fdf3c34",
  "policy_name": "policyName"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
