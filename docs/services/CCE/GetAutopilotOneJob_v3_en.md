# GetAutopilotOneJob

This API is used to query the details of a job in a specified project.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v2/projects/{{project_id}}/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    **Definition** 
    Job ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE GetAutopilotOneJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type. 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value**
    Job
  apiVersion
    string    **Definition** 
    API version. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    v2
  metadata.uid
    string    **Definition** 
    Job UUID. 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Job creation time. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Last update time of a job. 
    **Constraints** 
    N/A
    **Range**
    N/A 
    **Default Value**
    N/A
  spec.type
    string    **Definition** 
    Job type. 
    **Constraints** 
    N/A
    **Range** 
    N/A
    **Default Value**
    N/A
  spec.clusteruid
    string    **Definition** 
    Cluster ID. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  spec.resourceid
    string    **Definition** 
    Resource ID.
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.resourcename
    string    **Definition** 
    Resource name. 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  spec.extendparam.{*}
    string    **Definition** 
    Job scale-out parameters. 
    **Constraints** 
    N/A
    **Range**
    N/A 
    **Default Value**
    N/A
  status.status
    string    **Definition** 
    Job status. 
    **Constraints**
    N/A 
    **Range** 
    - **Initializing**: The job is not executed. 
    - **Running**: The job is being executed. 
    - **Failed**: The job fails to be executed. 
    - **Success**: The job has been executed. 
    
    **Default Value**
    N/A
  status.reason
    string    **Definition** 
    Cause of a job execution failure. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.completionTime
    string    **Definition** 
    Job completion time. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2025-09-02 10:23:38.987955 +0000 UTC",
    "uid": "e43c6f3b-87e6-11f0-be88-0255ac10003f",
    "updateTimestamp": "2025-09-02 11:26:03.218087 +0000 UTC"
  },
  "spec": {
    "clusteruid": "7ec8b73d-83db-11f0-8baa-0255ac10003e",
    "extendparam": {
      "claimrollback": "true",
      "node.zone": "cn-north-7c",
      "nodepooluid": "",
      "orderID": "CS25090218238EI5V",
      "v3-scaleup": "true"
    },
    "resourceid": "3b4410fa-87e6-11f0-be88-0255ac10003f",
    "resourcename": "node-iv28j9",
    "type": "ScaleupCluster"
  },
  "status": {
    "completionTime": "2025-09-02 11:26:03.218087 +0000 UTC",
    "reason": "Something bad happened at server, recycle resource",
    "status": "Failed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
