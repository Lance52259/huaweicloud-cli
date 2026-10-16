# CheckCloudServiceOperate

This API is used to check the integrity of the CMDB cloud service tree.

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
- Request: `GET /rest/cmdb/v3/cloud-services/{{indexName}}/action/check`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --indexName
    required    string    path    Indicates the cloud service index.
  --regionId
    required    string    query    Indicates the region ID. Obtain this parameter by calling the interface for querying region information.
```

## Examples

```bash
hcloud ManageOneOCHCS CheckCloudServiceOperate --cli-profile=profileName --indexName=value --regionId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorMessage": {
    "abnormalTreeStructure": [
      {
        "detail": "No subtree found, parent tree is CCE-Static_sa-fb-1",
        "index": "CCE-Static_sa-fb-1",
        "type": "Component"
      }
    ],
    "agentStatusAbnormal": [
      {
        "detail": "The agent status is abnormal.",
        "index": "127.0.0.1",
        "type": "agent"
      }
    ],
    "illegalVersion": {
      "detail": "The cloudService's version number is --,It's illegal.",
      "index": "CCE",
      "type": "CloudService"
    },
    "nodeIllegalIp": [
      {
        "detail": "The IP address of node CCE-PaaS-CFE-Mgr01_sa-fb-1 is incorrect.",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ],
    "nodeNotAssociatedWithHost": [
      {
        "detail": "Node CCE-PaaS-CFE-Mgr01_sa-fb-1 is not associated with a host.",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ],
    "nodeNotDeployAgent": [
      {
        "detail": "No agent is installed on node CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ]
  },
  "result": false
}
```

## Common Error Codes

No built-in error code data for this service.
