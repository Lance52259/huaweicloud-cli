# ListAddonPrecheckTasks

This API is used to obtain the results of the add-on check tasks in a cluster.


- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/addons/precheck/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --addon_instance_id
    optional    string    query    **Definition** 
    Add-on instance ID-based result selection. The ID can be obtained from the **items[].metadata.uid** field in [Listing Add-on Instances](cce_02_0326.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --task_id
    optional    string    query    **Definition**
    Add-on check task ID-based result selection. The ID can be obtained from the **status.items[].metadata.taskID** field in [Creating Add-on Check Tasks in Batches](BatchCreateAddonPrecheck.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --type
    optional    string    query    **Definition** 
    Add-on check type-based result selection 
    **Constraints** 
    N/A 
    **Range** 
    - **addonStatic**: add-on inspection when the add-on is running 
    - **addonUpgrade**: add-on check before an upgrade 
    
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE ListAddonPrecheckTasks/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE ListAddonPrecheckTasks/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "addon_instance_id": "value",
    "task_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE ListAddonPrecheckTasks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type. 
    **Range** 
    The value is fixed at 
    **AddonCheck**
  apiVersion
    string    **Definition** 
    API version. 
    **Range** 
    The value is fixed at **v3**.
  pageInfo.currentCount
    integer    **Definition** 
    Total number of all add-on check tasks. 
    **Range** 
    N/A
  items.[N].metadata.type
    string    **Definition** 
    Add-on check type. 
    **Range** 
    - **addonStatic**: add-on check when the add-on is running 
    - **addonUpgrade**: add-on check before an upgrade
  items.[N].metadata.taskID
    string    **Definition** 
    Add-on check task ID, which is used to query the task check result. 
    **Range** 
    N/A
  items.[N].metadata.addonTemplateName
    string    **Definition** 
    Add-on template name. 
    **Range** 
    Add-on template provided by CCE. You can obtain the value from the **items[].metadata.name** field in [Listing Add-on Templates](cce_02_0321.xml).
  items.[N].metadata.addonInstanceName
    string    **Definition** 
    Add-on instance name. 
    **Range** 
    N/A
  items.[N].metadata.addonInstanceID
    string    **Definition** 
    Add-on instance ID. 
    **Range** 
    N/A
  items.[N].metadata.createTimeStamp
    string    **Definition** 
    Creation time of an add-on check task. 
    **Range**
    N/A
  items.[N].metadata.expireTimeStamp
    string    **Definition** 
    Timeout duration of an add-on check task. This field is available only for tasks in the **Failed** or **Success** state. 
    **Range** 
    N/A
  items.[N].spec.addonTargetVersion
    string    **Definition** 
    Target version of an add-on upgrade. 
    **Range**
    N/A
  items.[N].status.status
    string    **Definition** 
    Status of an add-on check. 
    **Range** 
    - **Init**: The add-on check is initialized. 
    - **Running**: The add-on check is in progress. 
    - **Failed**: The add-on check is complete, and risks are found. 
    - **Success**: The add-on check is complete, and no risks are found.
  items.[N].status.message
    string    **Definition** 
    Add-on check results. 
    **Range**
    N/A
  items.[N].status.riskList.[N].riskName
    string    **Definition** 
    Risk item name. 
    **Range**
    N/A
  items.[N].status.riskList.[N].level
    string    **Definition** 
    Risk level.
    **Range** 
    - **Warning**: medium risk, which can be skipped 
    - **Fatal**: high risk, which cannot be skipped
  items.[N].status.riskList.[N].status
    string    **Definition** 
    Risk item check status. 
    **Range** 
    - **Init**: The risk item check is initialized. 
    - **Running**: The risk item check is in progress. 
    - **Failed**: The risk item check is complete, and risks are found. 
    - **Success**: The risk item check is complete, and no risks are found.
  items.[N].status.riskList.[N].message
    string    **Definition** 
    Risk check result description. 
    **Range** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "metadata": {
        "addonInstanceID": "1d43577d-4b50-4723-b05b-2121f47cb219",
        "addonInstanceName": "cceaddon-coredns",
        "addonTemplateName": "coredns",
        "createTimeStamp": "2025-08-05T17:10:44.648388+08:00",
        "expireTimeStamp": "2025-08-12T17:10:44.648388+08:00",
        "taskID": "8ca259cc-553b-11e9-926f-0255ac101a31",
        "type": "addonUpgrade"
      },
      "spec": {
        "addonTargetVersion": "3.0.4"
      },
      "status": {
        "message": "Addon task check finish",
        "status": "Failed"
      }
    }
  ],
  "kind": "AddonCheck",
  "pageInfo": {
    "currentCount": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
