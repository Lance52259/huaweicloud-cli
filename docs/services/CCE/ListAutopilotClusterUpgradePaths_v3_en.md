# ListAutopilotClusterUpgradePaths

This API is used to obtain the cluster upgrade path.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/clusterupgradepaths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ListAutopilotClusterUpgradePaths/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  upgradePaths.[N].version
    string    **Definition**
    Cluster version, which can be v1.19 or earlier (for example, **v1.19.16-r20**) or v1.21 or later (for example, **v1.21** or **v1.23**). For details, see CCE cluster version description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  upgradePaths.[N].platformVersion
    string    **Definition**
    CCE cluster platform version, which is an internal version under the cluster version (**version**). Platform versions are used to trace iterations in a major cluster version. They are unique within a major cluster version and recounted when the major cluster version changes.
    The format of **platformVersion** is **cce.X.Y**.
    - **X**: internal feature version, which indicates changes in features, patches, or OS support in the cluster version. The value starts from **1** and increases monotonically.
    - **Y** : patch version of an internal feature version. A patch version is only used for software package update after the feature version is released. No other modification is involved. The value starts from **0** and increases monotonically.
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  upgradePaths.[N].targetVersions.[N]
    array<string>    **Definition**
    Target version, for example, **v1.25.1-r0**. For details about the version format, see CCE cluster version description.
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
  "kind": "ClusterUpgradePaths",
  "metadata": {},
  "upgradePaths": [
    {
      "platformVersion": "cce.5.0",
      "targetVersions": [
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.25"
    },
    {
      "platformVersion": "cce.4.0",
      "targetVersions": [
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.25"
    },
    {
      "platformVersion": "cce.10.0",
      "targetVersions": [
        "v1.23.11-r0",
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.23"
    },
    {
      "platformVersion": "cce.9.0",
      "targetVersions": [
        "v1.23.11-r0",
        "v1.25.6-r0",
        "v1.27.3-r0"
      ],
      "version": "v1.23"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
