# ListAutopilotClusterUpgradeFeatureGates

This API is used to obtain the configuration of cluster upgrade feature gates.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/clusterupgradefeaturegates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CCE ListAutopilotClusterUpgradeFeatureGates/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  kind
    string    **Definition**
    Resource type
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
  upgradeFeatureGates.{*}
    string    **Definition**
    Feature gates, which are in the format of key-value pairs.
    - **Key**: can be **DisplayPreCheckDetail** (displaying details about all cluster check items before an upgrade), **EvsSnapshot** (using EVS snapshots to back up clusters), **LabelForSkippedNode** (labeling the nodes skipped during a cluster upgrade), or **UpgradeStrategy** (specifying cluster upgrade policies).
    - **Value**: can be **Support**, **Disable**, or **Default**, which is determined by default CCE rules.
    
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
  "kind": "ClusterUpgradeFeatureGates",
  "metadata": {},
  "upgradeFeatureGates": {
    "DisplayPreCheckDetail": "Support",
    "EvsSnapshot": "Support",
    "LabelForSkippedNode": "Support",
    "UpgradeStrategy": "Support"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
