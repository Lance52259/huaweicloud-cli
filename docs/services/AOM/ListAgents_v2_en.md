# ListAgents

This API is used to query the ICAgent installed on a cluster host or a custom host.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/{{cluster_id}}/{{namespace}}/agents`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    - Enter a cluster ID when a cluster host is queried.
    - Enter **apm** when a custom host is queried.
  --namespace
    required    string    path    - Enter a namespace when a cluster host is queried.
    - Enter **apm** when a custom host is queried.
```

## Examples

```bash
hcloud AOM ListAgents/v2 --cli-profile=profileName --project_id=value --cluster_id=value --namespace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "agentId": "7b****93-7**1-4**e-8**b-3d****35**84",
    "customHostTag": null,
    "devCloudId": "",
    "dotnetProbeVersion": "",
    "enterprise_project_id": "d64fbcc8-c296-4a6f-8988-6850dfb08b47",
    "extendInfo": null,
    "ip": "10.**.**.13",
    "lastModified": "1700577655170",
    "nodeName": "aom-docker-75079-iul66",
    "osType": "linux",
    "phpProbeVersion": "",
    "pinpointStatus": "",
    "pinpointVersion": "1.0.29",
    "reserved": "{\"cpu_used\":\"1.5\",\"goroutine_used\":9507,\"mem_used\":\"181556\",\"net_used\":0.1923828125}",
    "status": "running",
    "updateTime": "1701141177267",
    "version": "5.13.110.52"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
