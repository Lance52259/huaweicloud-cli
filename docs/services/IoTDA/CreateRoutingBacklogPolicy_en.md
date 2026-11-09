# CreateRoutingBacklogPolicy

This API is used by an application to create a data transfer and stacking policy in the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/routing-rule/backlog-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateRoutingBacklogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateRoutingBacklogPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backlog_size": 1073741823,
    "backlog_time": 86399,
    "description": "description",
    "policy_name": "policyName",
    "scope": "USER",
    "scope_value": "5bcaddda-75bf-4623-8c8d-26175c41fcca"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateRoutingBacklogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
