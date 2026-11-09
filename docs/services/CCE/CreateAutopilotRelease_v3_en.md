# CreateAutopilotRelease

This API is used to create a release.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/cam/v3/clusters/{{cluster_id}}/releases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --chart_id
    required    string    body    **Definition**
    Chart ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Release name
    **Constraints**
    The value must start with a lowercase letter and end with a lowercase letter or digit. Only lowercase letters, digits, and hyphens (-) are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  --namespace
    required    string    body    **Definition**
    Namespace to which a chart release belongs
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --version
    required    string    body    **Definition**
    Release version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Release description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --parameters.dry_run
    optional    boolean    body    **Definition**
    After this function is enabled, only chart parameters are verified, and installation is not performed.
    **Constraints**
    N/A
    **Range**
    - **true**: verification only
    - **false** : normal installation
    
    **Default Value**
    false
  --parameters.include_hooks
    optional    boolean    body    **Definition**
    Whether to enable hooks during an update or deletion
    **Constraints**
    N/A
    **Range**
    - **true**: Hooks are enabled.
    - **false** : Hooks are disabled.
    
    **Default Value**
    false
  --parameters.name_template
    optional    string    body    **Definition**
    Release name template
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --parameters.no_hooks
    optional    boolean    body    **Definition**
    Whether to disable hooks during installation
    **Constraints**
    N/A
    **Range**
    - **true**: Hooks are disabled.
    - **false** : Hooks are not disabled.
    
    **Default Value**
    false
  --parameters.recreate
    optional    boolean    body    **Definition**
    Whether to rebuild a release when it is updated. This field takes effect only when a specified release is updated.
    **Constraints**
    N/A
    **Range**
    - **true**: The release is rebuilt.
    - **false** : The release is not rebuilt.
    
    **Default Value**
    false
  --parameters.release_version
    optional    integer    body    **Definition**
    Version of the release to be rolled back
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --parameters.replace
    optional    boolean    body    **Definition**
    Whether to retain the **values** setting when a release is updated. This field takes effect only when a specified release is updated.
    **Constraints**
    N/A
    **Range**
    - **true**: The **values** setting is retained.
    - **false** : The **values** setting is not retained.
    
    **Default Value**
    false
  --parameters.reset_values
    optional    boolean    body    **Definition**
    Whether to reset the **values** setting when a release is updated. This field takes effect only when a specified release is updated.
    **Constraints**
    N/A
    **Range**
    - **true**: The **values** setting is reset.
    - **false** : The **values** setting is not reset.
    
    **Default Value**
    false
  --values.imagePullPolicy
    optional    string    body    **Definition**
    Image pull policy
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --values.imageTag
    optional    string    body    **Definition**
    Image tag
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateAutopilotRelease/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotRelease/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "chart_id": "af4b699e-018c-11ec-b8b0-0255ac100b05",
    "description": "",
    "name": "testwww",
    "namespace": "monitoring",
    "parameters": {
      "dry_run": false,
      "include_hooks": false,
      "name_template": "string",
      "no_hooks": false,
      "recreate": false,
      "release_version": 1,
      "replace": false,
      "reset_values": false
    },
    "values": {
      "imagePullPolicy": "IfNotPresent",
      "imageTag": "v2"
    },
    "version": "1.0.0"
  },
  "path": {
    "cluster_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateAutopilotRelease/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  chart_name
    string    **Definition**
    Chart name
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  chart_public
    boolean    **Definition**
    Whether the chart is public
    **Constraints**
    N/A
    **Range**
    - **true**: The chart is public.
    - **false** : The chart is not public.
    
    **Default Value**
    false
  chart_version
    string    **Definition**
    Chart version
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  cluster_id
    string    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  cluster_name
    string    **Definition**
    Cluster name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  create_at
    string    **Definition**
    Creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Release description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Release name
    **Constraints**
    The value must start with a lowercase letter and end with a lowercase letter or digit. Only lowercase letters, digits, and hyphens (-) are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  namespace
    string    **Definition**
    Namespace to which a chart release belongs
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  parameters
    string    **Definition**
    Release parameters
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  resources
    string    **Definition**
    Resources required by a release
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    string    **Definition**
    Release status
    **Constraints**
    N/A
    **Range**
    - **DEPLOYED**: The release has been deployed and is normal.
    - **DELETED**: The release has been deleted.
    - **FAILED**: The release failed to be deployed.
    - **DELETING**: The release is being deleted.
    - **PENDING_INSTALL**: The release is waiting to be installed.
    - **PENDING_UPGRADE**: The release is waiting to be upgraded.
    - **PENDING_ROLLBACK**: The release is waiting to be rolled back.
    - **UNKNOWN**: The release status is unknown, indicating that the release is abnormal. You can manually delete the release and reinstall it.
    
    **Default Value**
    N/A
  status_description
    string    **Definition**
    Release status description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  update_at
    string    **Definition**
    Update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  values
    string    **Definition**
    Release value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  version
    integer    **Definition**
    Release version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "chart_name": "deployment",
    "chart_public": false,
    "chart_version": "2.0.1",
    "cluster_id": "",
    "cluster_name": "test",
    "create_at": "2025-07-17T17:45:10+08:00",
    "name": "test",
    "namespace": "default",
    "status": "PENDING_INSTALL",
    "update_at": "2025-07-17T17:45:10+08:00",
    "values": {
      "Chartimage": {
        "App_image": "nginx:latest"
      },
      "Nginx": {
        "ContainerPort": 80,
        "Name": "nginx",
        "ServerPort": 8080
      }
    },
    "version": 1
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
