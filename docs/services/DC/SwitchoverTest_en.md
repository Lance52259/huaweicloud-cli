# SwitchoverTest

This API is used to perform a virtual interface switchover test.If there are two connections, automatic switchover between the connections is required for connectivity testing. If a switchover is performed, the virtual interface in use is disabled, and traffic is interrupted.You can perform two operations on a virtual interface:- Run the **shutdown** command to disable the virtual interface.- Run the **undo_shutdown** command to enable the virtual interface.If **shutdown** is selected for the switchover test, the virtual interface is in the **ADMIN_SHUTDOWN** state, and no operations can be performed on the virtual interface. If **undo_shutdown** is selected for the switchover test, the virtual interface is in the **ACTIVE** state.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/switchover-test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --switchover_test_record.operation
    optional    string    body    Specifies whether to perform a switchover test. Value options: **shutdown** and **undo_shutdown**
  --switchover_test_record.resource_id
    optional    string    body    Specifies the ID of the resource on which the switchover test is to be performed.
  --switchover_test_record.resource_type
    optional    string    body    Specifies the type of the resource on which the switchover test is to be performed.
```

## Examples

```bash
hcloud DC SwitchoverTest --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID.
  switchover_test_record.id
    string    Specifies the unique ID of the switchover test record.
  switchover_test_record.tenant_id
    string    Specifies the tenant ID.
  switchover_test_record.resource_id
    string    Specifies the ID of the resource on which the switchover test is to be performed.
  switchover_test_record.resource_type
    string    Specifies the type of the resource on which the switchover test is to be performed.
  switchover_test_record.operation
    string    Specifies whether to perform a switchover test. Value options: **shutdown** and **undo_shutdown**
  switchover_test_record.start_time
    string    Specifies the start time of the switchover test. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  switchover_test_record.end_time
    string    Specifies the end time of the switchover test. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  switchover_test_record.operate_status
    string    Specifies the switchover test status.
    
    - **STARTING**: initial status
    - **INPROGRESS**: delivering configuration
    - **COMPLETE**: configuration delivered
    - **ERROR**: Configuration delivery failed
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "f91634a12b116b6f946d7871f5b4de18",
  "switchover_test_record": {
    "end_time": "2023-10-09T18:41:23.000Z",
    "id": "862d61f1-d9ea-4093-ba0e-2b8d415e3ab3",
    "operate_status": "STARTING",
    "operation": "shutdown",
    "resource_id": "d0b3329c-0063-470c-b1dc-657656b2e540",
    "resource_type": "virtual_interface",
    "start_time": "2023-10-09T18:41:23.000Z",
    "tenant_id": "de58f033eb664102ba85e4a5db473ca5"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
