# RestartCluster

This API is used to restart a cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --restart.type
    required    string    body    Type of the cluster to be restarted. The value can be set to **cdm** only.
  --restart.group
    optional    string    body    Reserved field. When **restartLevel** is set to **SERVICE**, this parameter is mandatory and an empty string should be entered.
  --restart.instance
    optional    string    body    Reserved field. When **restartLevel** is set to **SERVICE**, this parameter is mandatory and an empty string should be entered.
  --restart.restartDelayTime
    optional    integer    body    Restart delay, in seconds
  --restart.restartLevel
    optional    string    body    Restart level
    - **SERVICE**: service restart 
    - **VM**: VM restart
    
    The default value is **SERVICE**.
  --restart.restartMode
    optional    string    body    Restart mode
    - **IMMEDIATELY**: immediate restart 
    - **FORCELY**: forcible restart 
    - **SOFTLY**: common restart 
    
    The default value is **IMMEDIATELY**. Forcibly restarting the service process will interrupt the service process and restart the VMs in the cluster.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM RestartCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM RestartCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "restart": {
      "group": "\"\"",
      "instance": "\"\"",
      "restartDelayTime": 0,
      "restartLevel": "SERVICE",
      "restartMode": "IMMEDIATELY",
      "type": "cdm"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM RestartCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobId
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": "ff8080815e59d92d015e5b27ccb0004d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
