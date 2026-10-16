# ShowAutopilotClusterUpgradeInfo

This API is used to obtain the cluster upgrade information.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/upgradeinfo`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE ShowAutopilotClusterUpgradeInfo/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  apiVersion
    string    **Definition**
    API version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.uid
    string    **Definition** 
    Unique ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.name
    string    **Definition** 
    Resource name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.labels.{*}
    string    **Definition** 
    Resource labels in key-value pairs. This is a reserved field. Inputting values will not work. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.annotations.{*}
    string    **Definition** 
    Resource annotations in the format of key-value pairs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Update time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.lastUpgradeInfo.phase
    string    **Definition**
    Upgrade task status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Pause**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  spec.lastUpgradeInfo.progress
    string    **Definition**
    Upgrade task progress
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.lastUpgradeInfo.completionTime
    string    **Definition**
    End time of an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.versionInfo.release
    string    **Definition**
    Official version, for example, **v1.19.10**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.versionInfo.patch
    string    **Definition**
    Patch version, for example, **r0**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.versionInfo.suggestPatch
    string    **Definition**
    Recommended target patch version, for example, **r0**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.versionInfo.targetVersions.[N]
    array<string>    **Definition**
    Target version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.upgradeFeatureGates.supportUpgradePageV4
    boolean    **Definition**
    Whether the cluster upgrade console supports v4. This field is used by the CCE console.
    **Constraints**
    N/A
    **Range**
    - **true**: v4 is supported.
    - **false** : v4 is not supported.
    
    **Default Value**
    N/A
  status.phase
    string    **Definition**
    Upgrade task status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Pause**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.progress
    string    **Definition**
    Upgrade task progress
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.completionTime
    string    **Definition**
    End time of an upgrade task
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
  "apiVersion": "v3",
  "kind": "UpgradeInfo",
  "metadata": {},
  "spec": {
    "lastUpgradeInfo": {
      "completionTime": "2023-11-25 11:18:54.478926 +0800 CST",
      "phase": "Success"
    },
    "upgradeFeatureGates": {
      "supportUpgradePageV4": true
    },
    "versionInfo": {
      "patch": "r0",
      "release": "v1.27.2",
      "suggestPatch": "r0",
      "targetVersions": [
        "v1.27.3-r0"
      ]
    }
  },
  "status": {
    "completionTime": "2023-11-25 11:18:54.478926 +0800 CST",
    "phase": "Success"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
