# UpdateRoutingRule

This API is used by an application to modify the configuration of a specific rule triggering condition on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/routing-rule/rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --rule_id
    required    string    path    **Parameter description**: ID of the rule triggering condition.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --active
    optional    boolean    body    **Parameter description**: whether the rule triggering condition is activated.
  --description
    optional    string    body    **Parameter description**: custom rule description.
  --rule_name
    optional    string    body    **Parameter description**: rule name.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --select
    optional    string    body    **Parameter description**: custom SQL **select** statement. The value can contain up to 2500 characters. When updating a SQL statement, you must transfer the **select** and **where** parameters. If you need to clear the value of this parameter, set the parameter value to an empty string. This parameter is used only by users of the Standard and Enterprise editions.
  --where
    optional    string    body    **Parameter description**: custom SQL **where** statement. The value can contain up to 2500 characters. When updating a SQL statement, you must transfer the **select** and **where** parameters. If you need to clear the value of this parameter, set the parameter value to an empty string. This parameter is used only by users of the Standard and Enterprise editions.
```

## Examples

1. Run `hcloud IoTDA UpdateRoutingRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateRoutingRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "active": true,
    "description": "value",
    "rule_name": "value",
    "select": "value",
    "where": "value"
  },
  "path": {
    "project_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud IoTDA UpdateRoutingRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    Unique ID of a rule triggering condition. The value is allocated by the platform during rule triggering condition creation.
  rule_name
    string    Custom rule name.
  description
    string    Custom rule description.
  subject.resource
    string    **Parameter description**: resource name.
    **Options**:
    - **device**: device.
    - **device.property**: device property.
    - **device.message**: device message.
    - **device.message.status**: device message status.
    - **device.status**: device status.
    - **batchtask**: batch task.
    - **product**: product.
    - **device.command.status**: asynchronous command status of the device.
  subject.event
    string    **Parameter description**: resource event.
    **Value**: The value range varies by resource type. **event** must be associated with **resource**. The mapping between **event** and **resource** is as follows:
    - **device** maps to **create** (device addition).
    - **device** maps to **delete** (device deletion).
    - **device** maps to **update** (device data change).
    - **device.status** maps to **update** (device status change).
    - **device.property** maps to **report** (device property reporting).
    - **device.message** maps to **report** (device message reporting).
    - **device.message.status** maps to **update** (device message status change).
    - **batchtask** maps to **update** (batch task status change).
    - **product** maps to **create** (product addition).
    - **product** maps to **delete** (product deletion).
    - **product** maps to **update** (product update).
    - **device.command.status** maps to **update** (update of the device asynchronous command status).
  app_type
    string    Application scope of the tenant rule. Options:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for resources in a resource space.
  app_id
    string    Resource space ID.
  select
    string    Custom SQL **select** statement. The value can contain up to 2500 characters. This parameter is used only by users of the Standard and Enterprise editions.
  where
    string    Custom SQL **where** statement. The value can contain up to 2500 characters. This parameter is used only by users of the Standard and Enterprise editions.
  active
    boolean    Whether the rule triggering condition is activated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": false,
  "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
  "app_type": "GLOBAL",
  "description": "description",
  "rule_id": "5bcaddda-75bf-4623-8c8d-26175c41fcca",
  "rule_name": "rulename",
  "select": "*",
  "subject": {
    "event": "create",
    "resource": "device"
  },
  "where": "product_id='d89c-44dd-8265-b1653d951ce0'"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
