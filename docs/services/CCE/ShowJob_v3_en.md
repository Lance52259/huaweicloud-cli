# ShowJob

This API is used to obtain information about a job via the job ID returned after a query request is delivered.
> - The URL for cluster management is in the format of **https://Endpoint/uri**. In the URL, **uri** indicates the resource path, that is, the path for API access.
> - You can call this API when:
>   - Creating or deleting a cluster
>   - Creating or deleting a node

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/jobs/{{job_id}}`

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
hcloud CCE ShowJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Job
  apiVersion
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  metadata.uid
    string    **Definition** 
    Job ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Time when a job was created 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Time when a job was updated 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.type
    string    **Definition** 
    Job type 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.clusterUID
    string    **Definition** 
    ID of the cluster where the job runs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.resourceID
    string    **Definition** 
    ID of the resource on which the job is executed 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.resourceName
    string    **Definition** 
    Name of the resource on which the job is executed 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.{*}
    string    **Definition** 
    Extended parameters 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.phase
    string    **Definition** 
    Job status. 
    **Constraints** 
    N/A 
    **Range** 
    - **Initializing**: The job is initialized. 
    - **Running**: The job is running. 
    - **Failed**: The job failed. 
    - **Success**: The job succeeded. 
    
    **Default Value** 
    N/A
  status.reason
    string    Reason why the job is in the current state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Job",
  "metadata": {
    "creationTimestamp": "2018-08-02 08:12:40.672772389 +0000 UTC",
    "uid": "354331b2c-229a-11e8-9c75-0255ac100ceb",
    "updateTimestamp": "2018-08-02 08:21:50.478108569 +0000 UTC"
  },
  "spec": {
    "clusterUID": "4d1ecb2c-229a-11e8-9c75-0255ac100ceb",
    "extendParam": {
      "serverID": "bc467e3a-2338-11e8-825b-0255ac100c13"
    },
    "resourceID": "6f4dcb2c-229a-11e8-9c75-0255ac100ceb",
    "resourceName": "cluster-name",
    "subJobs": [
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2018-08-02 03:52:34.615819618 +0000 UTC",
          "uid": "fd474fab-9606-11e8-baa9-0255ac10215d",
          "updateTimestamp": "2018-08-02 04:05:29.196243031 +0000 UTC"
        },
        "spec": {
          "clusterUID": "fcc72de0-9606-11e8-baa8-0255ac10215d",
          "extendParam": {
            "serverID": "fd3b4ac0-9606-11e8-baa8-0255ac10215d"
          },
          "resourceID": "fd3b4ac0-9606-11e8-baa8-0255ac10215d",
          "type": "InstallMaster"
        },
        "status": {
          "phase": "Success"
        }
      },
      {
        "apiVersion": "v3",
        "kind": "Job",
        "metadata": {
          "creationTimestamp": "2018-08-02 03:52:33.859150791 +0000 UTC",
          "uid": "fd474f82-9606-11e8-baa8-0255ac10215d",
          "updateTimestamp": "2018-08-02 03:52:34.615655429 +0000 UTC"
        },
        "spec": {
          "clusterUID": "fcc72de0-9606-11e8-baa8-0255ac10215d",
          "type": "CreatePSMCert"
        },
        "status": {
          "phase": "Success"
        }
      }
    ],
    "type": "CreateCluster"
  },
  "status": {
    "phase": "Running",
    "reason": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
