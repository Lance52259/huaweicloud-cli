# AddNodesToNodePool

This API is used to manage a node in a customized node pool of a cluster. Spot instances are not supported. 
> - ECSs, DeHs, and BMSs can be managed. > - The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/nodes/add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepool_id
    required    string    path    Node pool ID.
  --apiVersion
    required    string    body    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range**
    N/A 
    **Default Value** 
    v3
  --kind
    required    string    body    **Definition** 
    API type 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    List
  --nodeList.[N].serverID
    required    string    body    **Definition** Server ID, which can be obtained from the ECS or BMS console. > To obtain the server ID, log in to the management console, choose **Service List** > **Compute** > **Elastic Cloud Server** or **Bare Metal Server**, click the server name, and copy the server ID on the server details page. **Constraints** N/A **Range** N/A **Default Value** N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE AddNodesToNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE AddNodesToNodePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "nodeList": [
      {
        "serverID": "string"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE AddNodesToNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobid
    string    **Definition** 
    ID returned after a job is submitted. This ID can be used to query the execution of the job. 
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
  "jobid": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
