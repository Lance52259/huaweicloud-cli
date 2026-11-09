# CreateDesktopPoolChangeOrder

Changes yearly/monthly desktop pool orders in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pool/periodic/change/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --add_sub_resources_param
    optional    string    body    -
  --add_sub_resources_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --add_sub_resources_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --add_sub_resources_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --add_sub_resources_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --add_sub_resources_param.sub_resource_sku
    optional    string    body    Add an appendant resource SKU code.
  --add_volume_param
    optional    string    body    -
  --add_volume_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --add_volume_param.desktop_pool_disk_id
    optional    string    body    ID of the disk to be added to the desktop pool. This parameter is mandatory when disks are inconsistent.
  --add_volume_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --add_volume_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --add_volume_param.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --add_volume_param.kms_id
    optional    string    body    ID of the key that is transferred when the disk is encrypted.
  --add_volume_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --add_volume_param.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --add_volume_param.volume_size
    optional    integer    body    Size of the newly added disk.
  --add_volume_param.volume_type
    optional    string    body    Type of the newly added disk.
  --agency_urn
    optional    string    body    URN of the agency authorized to billing services. This parameter is mandatory when you use the RAM shared key to create a yearly/monthly desktop, add a yearly/monthly disk, or rebuild the system.
  --change_image_param.delay_time
    optional    integer    body    Time reserved for users to save data during immediate recomposing (unit: minute).
  --change_image_param.desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --change_image_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --change_image_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --change_image_param.encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --change_image_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --change_image_param.image_id
    optional    string    body    KooGallery image ID. **image_id** is recommended.
  --change_image_param.image_spec_code
    optional    string    body    specCode of the KooGallery image. This parameter will be disabled soon. If both **image_spec_code** and **image_id** are set, the value of **image_id** is used. The two parameters cannot be empty at the same time.
  --change_image_param.image_type
    optional    string    body    Image type. This parameter is only required for system disk rebuilding or image replacement.
    
    - **private**: private image
    - **gold**: public image.
  --change_image_param.kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
  --change_image_param.message
    optional    string    body    Message sent to a user when a system disk recomposing task is delivered.
  --change_image_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --delete_sub_resources_param
    optional    string    body    -
  --delete_sub_resources_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --delete_sub_resources_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --delete_sub_resources_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --delete_sub_resources_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --delete_sub_resources_param.sub_resource_type
    optional    string    body    Type of the appendant resource to be deleted: DESKTOP_SHARER (desktop collaboration resource)
  --extend_volume_param
    optional    string    body    -
  --extend_volume_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --extend_volume_param.desktop_pool_disk_id
    optional    string    body    ID of the disk to be expanded in the desktop pool.
  --extend_volume_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --extend_volume_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --extend_volume_param.new_size
    optional    integer    body    New disk size. The size must be larger than that specified in the current desktop pool template in an entire-pool operation.
  --extend_volume_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --resize_param
    optional    string    body    -
  --resize_param.desktop_ids.[N]
    optional    array<string>    body    IDs of yearly/monthly desktops. Common desktop IDs and pooled desktop IDs cannot coexist.
  --resize_param.desktop_pool_id
    optional    string    body    Desktop pool ID. If both **desktop_pool_id** and **desktop_ids** are set, the value of **desktop_ids** is used. The two parameters cannot be empty at the same time.
  --resize_param.handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --resize_param.mode
    optional    string    body    Whether specifications can be modified when the desktop is started. The value is fixed to **STOP_DESKTOP**. If the desktop has been started, the desktop will be stopped before the specifications are modified.
  --resize_param.product_id
    optional    string    body    Product ID of the target specifications.
  --resize_param.promotion_plan_id
    optional    string    body    Promotion plan ID.
  --type
    optional    string    body    Order placement type.
    - ADD_VOLUME: Add a disk.
    - EXTEND_VOLUME: expands the disk capacity.
    - RESIZE: Modify specifications.
    - CHANGE_IMAGE: switches images.
    - ADD_SUB_RESOURCES: purchasing desktop collaboration resources
    - DELETE_SUB_RESOURCES: unsubscribes from desktop collaboration resources.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDesktopPoolChangeOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopPoolChangeOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_sub_resources_param": {
      "desktop_ids": [
        {}
      ],
      "desktop_pool_id": "string",
      "handle_type": "ONLY_FOR_EXPAND",
      "promotion_plan_id": "string",
      "sub_resource_sku": "string"
    },
    "add_volume_param": {
      "desktop_ids": [
        {}
      ],
      "desktop_pool_disk_id": "string",
      "desktop_pool_id": "string",
      "handle_type": "ONLY_FOR_EXPAND",
      "iops": 0,
      "kms_id": "string",
      "promotion_plan_id": "string",
      "throughput": 0,
      "volume_size": 0,
      "volume_type": "string"
    },
    "agency_urn": "string",
    "change_image_param": {
      "delay_time": 0,
      "desktop_ids": [
        {}
      ],
      "desktop_pool_id": "string",
      "encrypt_type": "KEEP",
      "handle_type": "ONLY_FOR_EXPAND",
      "image_id": "string",
      "image_spec_code": "string",
      "image_type": "string",
      "kms_id": "string",
      "message": "string",
      "promotion_plan_id": "string"
    },
    "delete_sub_resources_param": {
      "desktop_ids": [
        {}
      ],
      "desktop_pool_id": "string",
      "handle_type": "ONLY_FOR_EXPAND",
      "promotion_plan_id": "string",
      "sub_resource_type": "string"
    },
    "extend_volume_param": {
      "desktop_ids": [
        {}
      ],
      "desktop_pool_disk_id": "string",
      "desktop_pool_id": "string",
      "handle_type": "ONLY_FOR_EXPAND",
      "new_size": 0,
      "promotion_plan_id": "string"
    },
    "resize_param": {
      "desktop_ids": [
        {}
      ],
      "desktop_pool_id": "string",
      "handle_type": "ONLY_FOR_EXPAND",
      "mode": "string",
      "product_id": "string",
      "promotion_plan_id": "string"
    },
    "type": "ADD_VOLUME"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateDesktopPoolChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orders.[N].order_id
    string    Order ID.
  orders.[N].job_id
    string    Job ID.
  orders.[N].order_status
    integer    Order status. The value can be **0** (initialized), **1** (to be reviewed), **2** (to be refunded), **3** (being processed), **4** (canceled), **5** (completed), **6** (to be paid); **7** (being compensated), **8** (to be approved), **9** (to be confirmed), **10** (to be shipped), **11** (to be received), **12** (to be picked up), **13** (being replaced), or **14** (to be received by the seller).
  orders.[N].result
    string    Result. The value can be **SUCCESS** or **FAIL**.
  orders.[N].result_code
    string    If **result** is set to **FAIL**, this parameter is mandatory, indicating the failure cause of the order.
  orders.[N].result_msg
    string    Failure information, which is used together with **result_code**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orders": [
    {
      "order_id": "CS25052414519W9OP",
      "order_status": 6
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
