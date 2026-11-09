# PatchNodeConfig

This API is used to update custom node configurations of a resource pool. This API is used when you need to adjust resource allocation policies of resource pool nodes, update performance parameters, create or delete image warm-up tasks, or change other custom configurations. Before using this API, ensure that the resource pool node exists and you have the administrator permission. After the update, the custom configurations of the resource pool node will be updated and take effect, and related changes will be recorded for subsequent query. If the resource pool node does not exist, you do not have the operation permission, or the configuration parameter format is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PATCH /v2/{{project_id}}/pools/{{pool_name}}/node-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Pool name.
  --spec.configs.cpu_manager.mode
    optional    string    body    **Definition**: CPU management policy mode.
    **Constraints**: N/A.
    **Range**:
    - **static**: static core binding.
    - **none**: no binding.
    **Default Value**: N/A.
  --spec.configs.drop_cache.mode
    optional    string    body    **Definition**: Cache clearing switch.
    **Constraints**: N/A.
    **Range**:
    - **enable**: enables the function.
    - **disable**: disables the function.
    **Default Value**: N/A.
  --spec.configs.image_warm_up.[N].creationTimestamp
    optional    string    body    **Definition**: Creation time of the image warm-up task.
    **Constraints**: Optional. If you do not specify this field when adding a task, the system fills the current time automatically.
    **Range**: Time in RFC3339 format, for example, 2026-08-14T19:53:27+08:00.
    **Default Value**: N/A.
  --spec.configs.image_warm_up.[N].id
    optional    string    body    **Definition**: Image warm-up task ID.
    **Constraints**: Optional. If you do not specify this field when adding a task, the system automatically generates it in the format of image-warm-up-task-<uuid>. This field is mandatory when deleting an existing task and is used to identify the task by ID.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.configs.image_warm_up.[N].image
    optional    string    body    **Definition**: Image address to be warmed up, for example, swr.xxx.com/namespace/repository:v1.0.
    **Constraints**: Mandatory. Image addresses cannot be duplicated in the same request.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.configs.image_warm_up.[N].name
    optional    string    body    **Definition**: Image warm-up task name.
    **Constraints**: Mandatory. Consists of 4 to 32 lowercase letters, digits, or hyphens (-), starting with a letter and ending with a letter or digit. Task names cannot be duplicated in the same request.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.configs.image_warm_up.[N].type
    optional    string    body    **Definition**: Image type.
    **Constraints**: Mandatory. It specifies the source type of the image.
    **Range**:
    - **SWR**: HUAWEI CLOUD Container Registry Service.
    **Default Value**: N/A.
  --spec.configs.transparent_hugepage.mode
    optional    string    body    **Definition**: Transparent huge page mode.
    **Constraints**: N/A.
    **Range**:
    - **always**: always enabled.
    - **madvise**: enabled as suggested.
    - **never**: disabled.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts PatchNodeConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts PatchNodeConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "spec": {
      "configs": {
        "cpu_manager": {
          "mode": "none"
        },
        "drop_cache": {
          "mode": "disable"
        },
        "image_warm_up": [
          {
            "creationTimestamp": "2026-08-14T19:53:27+08:00",
            "id": "image-warm-up-task-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
            "image": "swr.xxx.com/namespace/repository:v1.0",
            "name": "warmup-task-1",
            "type": "SWR"
          }
        ],
        "transparent_hugepage": {
          "mode": "never"
        }
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts PatchNodeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: The value is fixed at **v2**.
    **Range**: N/A.
  kind
    string    **Definition**: The value is fixed at **NodeConfig**.
    **Range**: N/A.
  metadata.name
    string    **Definition**: The value is fixed at **node-config**.
    **Range**: N/A.
  spec.configs.image_warm_up.[N].id
    string    **Definition**: Image warm-up task ID.
    **Constraints**: Automatically generated by the system.
    **Range**: N/A.
    **Default Value**: N/A.
  spec.configs.image_warm_up.[N].name
    string    **Definition**: Image warm-up task name.
    **Constraints**: Consists of 4 to 32 lowercase letters, digits, or hyphens (-).
    **Range**: N/A.
    **Default Value**: N/A.
  spec.configs.image_warm_up.[N].creationTimestamp
    string    **Definition**: Creation time of the image warm-up task.
    **Constraints**: Automatically filled in by the system.
    **Range**: Time in RFC3339 format.
    **Default Value**: N/A.
  spec.configs.image_warm_up.[N].type
    string    **Definition**: Image type.
    **Constraints**: N/A.
    **Range**: SWR.
    **Default Value**: N/A.
  spec.configs.image_warm_up.[N].image
    string    **Definition**: Image address to be warmed up.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  spec.configs.cpu_manager.mode
    string    **Definition**: CPU management policy mode.
    **Constraints**: N/A.
    **Range**: static or none.
    **Default Value**: N/A.
  spec.configs.drop_cache.mode
    string    **Definition**: Cache clearing switch.
    **Constraints**: N/A.
    **Range**: enable or disable.
    **Default Value**: N/A.
  spec.configs.transparent_hugepage.mode
    string    **Definition**: Transparent huge page mode.
    **Constraints**: N/A.
    **Range**: always, madvise, or never.
    **Default Value**: N/A.
  status.phase
    string    **Definition**: Execution status of node configurations.
    **Constraints**: N/A.
    **Range**:
    - **Pending**: The plugin is being installed.
    - **Running**: All of the plugin instances are running. This specifies that the plugin runs properly.
    - **Updating**: The plugin is being updated.
    - **Abnormal**: The plugin instances are abnormal and the plugin cannot be used. You can click the status to view the failure cause.
    - **Deleting**: The plugin is being deleted.
    **Default Value**: N/A.
  status.configsStatus.image_warm_up.state
    string    **Definition**: Overall status of image warm-up tasks.
    **Constraints**: N/A.
    **Range**:
    - **Success**: All succeed. All images are warmed up successfully on all nodes.
    - **Failed**: All fail. All images fail to be warmed up on all nodes.
    - **Pulling**: The image is being warmed up.
    - **PartialCompletion**: Partially complete. Some images or nodes succeed, and others fail.
    - **Unknown**: Unknown status. Parsing data reported by nodes is abnormal.
    **Default Value**: N/A.
  status.configsStatus.image_warm_up.message
    string    **Definition**: Detailed result information about image warm-up tasks (in JSON string format), including the following fields:
    - successfulImages: list of images that are warmed up successfully
    - failedImages: list of images that fail to be warmed up
    - partialSuccess: list of images that are warmed up successfully on some nodes
    - pendingImages: list of images that have not been warmed up yet
    - additionalInfos: additional information such as failure causes (for example, the image does not exist, the pull times out, the pull fails, or the manifest does not exist in the image repository)
    - successfulImagesConfig: configuration details of images that are warmed up successfully (id, name, creationTimestamp, type, and image)
    - failedImagesConfig: configuration details of images that fail to be warmed up
    - partialSuccessConfig: configuration details of images that are partially warmed up successfully
    - pendingImagesConfig: configuration details of images to be warmed up
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{     \"apiVersion\": \"v2\",     \"kind\": \"NodeConfig\",     \"metadata\": {         \"name\": \"node-config\"     },     \"spec\": {         \"configs\": {             \"cpu_manager\": {                 \"mode\": \"static/none\"             },             \"drop_cache\": {                 \"mode\": \"enable/disable\"             },             \"transparent_hugepage\": {                 \"mode\": \"always/madvise/never\"             }         }     },     \"status\": {         \"phase\": \"Updating\"     } }"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
