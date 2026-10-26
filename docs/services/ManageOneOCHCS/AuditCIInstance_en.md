# AuditCIInstance

Report resource reconciliation. After receiving a reconciliation request, a third party invokes this interface to report resources.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/cmdb/v1/instances/audit/{{className}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --className
    required    string    path    Resource type identifier.
  --datas.[N].{*}
    required    object    body    Data.
  --errorMessage
    optional    string    body    Error message. This parameter is optional for resource reconciliation. The error message must be entered if ABNORMAL resources are reported.
  --reportState
    optional    string    body    Resource status when data is reported. This parameter is optional for resource reconciliation. The default value is NORMAL. ABABNORMAL indicates that an exception occurs when the third-party access system generates the data to be reported.
  --supportResClass.[N]
    optional    array<string>    body    Resource type. This parameter is mandatory for resource reconciliation. All resource types supported by the system.
  --taskId
    optional    string    body    Task ID. This parameter is mandatory for resource reconciliation. The value contains a maximum of 128 characters.The ID is the scheduling task ID of the corresponding resource. You can query the TBL_SCHDLR_TASK_ITEM table to obtain the ID. The resource can be reported successfully only when the task is being executed.
  --timeStamp
    optional    integer    body    Timestamp when a resource is reported. This parameter is mandatory when the asynchronous resource reporting interface is invoked.
  --totalNum
    optional    integer    body    Total number of a specific type of resources. This parameter is mandatory for resource reconciliation.value -1 indicates that the data report this time is incomplete.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS AuditCIInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS AuditCIInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datas": [
      {
        "{*}": "value"
      }
    ],
    "errorMessage": "value",
    "reportState": "value",
    "supportResClass": [
      {}
    ],
    "taskId": "value",
    "timeStamp": 1,
    "totalNum": 1
  },
  "path": {
    "className": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS AuditCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
