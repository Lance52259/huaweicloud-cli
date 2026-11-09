# CreateRoutingFlowControlPolicy

This API is used by an application to create a data forwarding flow control policy on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/routing-rule/flowcontrol-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: Instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --description
    optional    string    body    **Parameter description**: Description of a custom data transfer flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --limit
    optional    integer    body    **Parameter description**: Flow control size for data forwarding. The value is an integer ranging from 1 to 1000, in TPS. The default value is **1000**.
  --policy_name
    optional    string    body    **Parameter description**: Name of a data flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --scope
    optional    string    body    **Parameter description**: Scope of a flow control policy.
    **Options**:
    - **USER**: tenant-level flow control policy
    - **CHANNEL**: forwarding channel-level flow control policy
    - **RULE**: forwarding rule-level flow control policy
    - **ACTION**: forwarding action-level flow control policy
  --scope_value
    optional    string    body    **Parameter description**: Additional value of the flow control policy scope.
    If **scope** is set to **USER**, this parameter is optional, indicating tenant-level flow control.
    If **scope** is set to **CHANNEL**, this parameter can be set to **HTTP_FORWARDING**, **DIS_FORWARDING**, **OBS_FORWARDING**, **AMQP_FORWARDING**, or **DMS_KAFKA_FORWARDING**.
    If **scope** is set to **RULE**, set this parameter to the corresponding rule ID.
    If **scope** is set to **ACTION**, set this parameter to the corresponding action ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateRoutingFlowControlPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateRoutingFlowControlPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "limit": 1000,
    "policy_name": "policyName",
    "scope": "CHANNEL",
    "scope_value": "HTTP_FORWARDING"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateRoutingFlowControlPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  policy_id
    string    **Parameter description**: ID of the flow control policy. The value of this parameter is unique and is allocated by the platform during policy creation.
  policy_name
    string    **Parameter description**: Name of a data flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  description
    string    **Parameter description**: Description of a custom data transfer flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  scope
    string    **Parameter description**: Scope of a flow control policy.
    **Options**:
    - **USER**: tenant-level flow control policy
    - **CHANNEL**: forwarding channel-level flow control policy
    - **RULE**: forwarding rule-level flow control policy
    - **ACTION**: forwarding action-level flow control policy
  scope_value
    string    **Parameter description**: Additional value of the flow control policy scope.
    If **scope** is set to **USER**, this parameter is optional, indicating tenant-level flow control.
    If **scope** is set to **CHANNEL**, this parameter can be set to **HTTP_FORWARDING**, **DIS_FORWARDING**, **OBS_FORWARDING**, **AMQP_FORWARDING**, or **DMS_KAFKA_FORWARDING**.
    If **scope** is set to **RULE**, set this parameter to the corresponding rule ID.
    If **scope** is set to **ACTION**, set this parameter to the corresponding action ID.
  limit
    integer    **Parameter description**: Flow control size for data forwarding. The value is an integer ranging from 1 to 1000, in TPS. The default value is **1000**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "description": "description",
  "limit": 10,
  "policy_id": "adadd5cb-6383-4b5b-a65c-f8c92fdf3c34",
  "policy_name": "policyName",
  "scope": "CHANNEL",
  "scope_value": "HTTP_FORWARDING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
