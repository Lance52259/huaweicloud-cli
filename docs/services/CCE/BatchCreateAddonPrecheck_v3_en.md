# BatchCreateAddonPrecheck

This API is used to create add-on check tasks in batches in a specified cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/addons/precheck`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --apiVersion
    required    string    body    **Definition** 
    API version. 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    The value is fixed at **v3**. 
    **Default Value** 
    v3
  --kind
    required    string    body    **Definition** 
    API type. 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    The value is fixed at **AddonCheck**. 
    **Default Value** 
    AddonCheck
  --spec.addonList.[N].addonInstanceID
    required    string    body    **Definition** 
    Add-on instance ID, which can be obtained from the **items[].metadata.uid** field in [Listing Add-on Instances](cce_02_0326.xml).
    **Constraints** 
    This parameter is mandatory. 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --spec.addonList.[N].addonTemplateName
    required    string    body    **Definition** 
    Add-on template name. 
    **Constraints** 
    N/A 
    **Range** 
    Add-on template supported by CCE. 
    **Default Value** 
    N/A
  --spec.addonList.[N].type
    required    string    body    **Definition** 
    Add-on check type. 
    **Constraints** 
    This parameter is mandatory. 
    **Range**
    - **addonStatic**: add-on check when the add-on is running 
    - **addonUpgrade**: add-on check before an upgrade 
    
    **Default Value**
    N/A
  --spec.clusterID
    required    string    body    **Definition** 
    Cluster ID.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value**
    N/A
  --spec.addonList.[N].targetVersion
    optional    string    body    **Definition**
    Target version of an add-on upgrade. 
    **Constraints**
    This parameter is mandatory in the add-on upgrade scenario. 
    **Range** 
    Add-on version provided by CCE. You can obtain the value from the **items[].spec.versions.version** field in [Listing Add-on Templates](cce_02_0321.xml). 
    **Default Value** 
    N/A
  --spec.addonList.[N].values.{*}
    optional    object    body    **Definition** 
    Add-on template edit or upgrade parameters (which vary depending on add-ons). Set the parameters accordingly. 
    **Constraints** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE BatchCreateAddonPrecheck/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE BatchCreateAddonPrecheck/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "addonList": [
        {
          "addonInstanceID": "string",
          "addonTemplateName": "string",
          "targetVersion": "string",
          "type": "addonStatic",
          "values": {
            "{*}": "value"
          }
        }
      ],
      "clusterID": "string"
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
hcloud CCE BatchCreateAddonPrecheck/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    **Definition** 
    API type. 
    **Constraints** 
    The value cannot be changed. 
    **Range** The value is fixed at **AddonCheck**. 
    **Default Value** 
    AddonCheck
  apiVersion
    string    **Definition** 
    API version. 
    **Constraints** 
    The value cannot be changed.
    **Range** 
    The value is fixed at **v3**. 
    **Default Value** 
    v3
  spec.clusterID
    string    **Definition** 
    Cluster ID.
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value**
    N/A
  spec.addonList.[N].addonTemplateName
    string    **Definition** 
    Add-on template name. 
    **Constraints** 
    N/A 
    **Range** 
    Add-on template supported by CCE. 
    **Default Value** 
    N/A
  spec.addonList.[N].addonInstanceID
    string    **Definition** 
    Add-on instance ID, which can be obtained from the **items[].metadata.uid** field in [Listing Add-on Instances](cce_02_0326.xml).
    **Constraints** 
    This parameter is mandatory. 
    **Range**
    N/A 
    **Default Value** 
    N/A
  spec.addonList.[N].targetVersion
    string    **Definition**
    Target version of an add-on upgrade. 
    **Constraints**
    This parameter is mandatory in the add-on upgrade scenario. 
    **Range** 
    Add-on version provided by CCE. You can obtain the value from the **items[].spec.versions.version** field in [Listing Add-on Templates](cce_02_0321.xml). 
    **Default Value** 
    N/A
  spec.addonList.[N].type
    string    **Definition** 
    Add-on check type. 
    **Constraints** 
    This parameter is mandatory. 
    **Range**
    - **addonStatic**: add-on check when the add-on is running 
    - **addonUpgrade**: add-on check before an upgrade 
    
    **Default Value**
    N/A
  spec.addonList.[N].values.{*}
    object    **Definition** 
    Add-on template edit or upgrade parameters (which vary depending on add-ons). Set the parameters accordingly. 
    **Constraints** 
    N/A
  status.items.[N].metadata.type
    string    **Definition** 
    Add-on check type. 
    **Range** 
    - **addonStatic**: add-on check when the add-on is running 
    - **addonUpgrade**: add-on check before an upgrade
  status.items.[N].metadata.taskID
    string    **Definition** 
    Add-on check task ID, which is used to query the task check result. 
    **Range** 
    N/A
  status.items.[N].metadata.addonTemplateName
    string    **Definition** 
    Add-on template name. 
    **Range** 
    Add-on template provided by CCE. You can obtain the value from the **items[].metadata.name** field in [Listing Add-on Templates](cce_02_0321.xml).
  status.items.[N].metadata.addonInstanceName
    string    **Definition** 
    Add-on instance name. 
    **Range** 
    N/A
  status.items.[N].metadata.addonInstanceID
    string    **Definition** 
    Add-on instance ID. 
    **Range** 
    N/A
  status.items.[N].metadata.createTimeStamp
    string    **Definition** 
    Creation time of an add-on check task. 
    **Range**
    N/A
  status.items.[N].metadata.expireTimeStamp
    string    **Definition** 
    Timeout duration of an add-on check task. This field is available only for tasks in the **Failed** or **Success** state. 
    **Range** 
    N/A
  status.items.[N].spec.addonTargetVersion
    string    **Definition** 
    Target version of an add-on upgrade. 
    **Range**
    N/A
  status.items.[N].status.status
    string    **Definition** 
    Status of an add-on check. 
    **Range** 
    - **Init**: The add-on check is initialized. 
    - **Running**: The add-on check is in progress. 
    - **Failed**: The add-on check is complete, and risks are found. 
    - **Success**: The add-on check is complete, and no risks are found.
  status.items.[N].status.message
    string    **Definition** 
    Add-on check results. 
    **Range**
    N/A
  status.items.[N].status.riskList.[N].riskName
    string    **Definition** 
    Risk item name. 
    **Range**
    N/A
  status.items.[N].status.riskList.[N].level
    string    **Definition** 
    Risk level.
    **Range** 
    - **Warning**: medium risk, which can be skipped 
    - **Fatal**: high risk, which cannot be skipped
  status.items.[N].status.riskList.[N].status
    string    **Definition** 
    Risk item check status. 
    **Range** 
    - **Init**: The risk item check is initialized. 
    - **Running**: The risk item check is in progress. 
    - **Failed**: The risk item check is complete, and risks are found. 
    - **Success**: The risk item check is complete, and no risks are found.
  status.items.[N].status.riskList.[N].message
    string    **Definition** 
    Risk check result description. 
    **Range** 
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "AddonCheck",
  "spec": {
    "addonList": [
      {
        "addonInstanceID": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
        "addonTemplateName": "coredns",
        "type": "addonUpgrade",
        "values": {
          "basic": {
            "cluster_ip": "10.247.3.10",
            "image_version": "1.17.15",
            "platform": "linux-amd64",
            "rbac_enabled": true,
            "swr_addr": "",
            "swr_user": "hwofficial"
          },
          "custom": {
            "cluster_id": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
            "stub_domains": {},
            "tenant_id": "0504201b6c80256b2f08c0099f0c8fe4",
            "upstream_nameservers": []
          },
          "flavor": {
            "name": 2500,
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "500m",
                "limitsMem": "512Mi",
                "name": "coredns",
                "requestsCpu": "500m",
                "requestsMem": "512Mi"
              }
            ]
          }
        }
      }
    ],
    "clusterID": "6b400e1c-4368-11f0-ba56-0255ac100037"
  },
  "status": {
    "items": [
      {
        "metadata": {
          "addonInstanceID": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
          "addonInstanceName": "cceaddon-coredns",
          "addonTemplateName": "coredns",
          "createTimeStamp": "2025-08-13T11:24:37.312017086+08:00",
          "taskID": "22386048-d955-4409-bc71-20cc2b774245",
          "type": "addonUpgrade"
        },
        "spec": {
          "addonTargetVersion": "1.27.1"
        },
        "status": {
          "riskList": [
            {
              "level": "Warning",
              "riskName": "K8sResourceModified",
              "status": "Init"
            },
            {
              "level": "Warning",
              "riskName": "AddonValidate",
              "status": "Init"
            },
            {
              "level": "Warning",
              "riskName": "AddonStatus",
              "status": "Init"
            }
          ],
          "status": "Init"
        }
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
