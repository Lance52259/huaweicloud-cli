# CreateDesktopPoolChangeOrder

包周期桌面池批量变更下单。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pool/periodic/change/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --add_sub_resources_param
    optional    string    body    -
  --add_sub_resources_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --add_sub_resources_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --add_sub_resources_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --add_sub_resources_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --add_sub_resources_param.sub_resource_sku
    optional    string    body    新增附属资源SKU码。
  --add_volume_param
    optional    string    body    -
  --add_volume_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --add_volume_param.desktop_pool_disk_id
    optional    string    body    需要添加的的桌面池磁盘ID，修复不一致磁盘必传。
  --add_volume_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --add_volume_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --add_volume_param.iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --add_volume_param.kms_id
    optional    string    body    如果磁盘加密，传递的密钥Id。
  --add_volume_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --add_volume_param.throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --add_volume_param.volume_size
    optional    integer    body    新增磁盘大小。
  --add_volume_param.volume_type
    optional    string    body    新增磁盘类型。
  --agency_urn
    optional    string    body    授权给Billing服务的委托URN。使用RAM共享密钥创建包周期云桌面或添加包周期磁盘、重建系统时，需要传入该字段。
  --change_image_param.delay_time
    optional    integer    body    立即重建时给用户预留的保存数据的时间（单位：分钟）。
  --change_image_param.desktop_ids.[N]
    optional    array<string>    body    桌面id。
  --change_image_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --change_image_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --change_image_param.encrypt_type
    optional    string    body    加密类型。
    - KEEP：保持原有加密状态
    - UNENCRYPTED：不加密
    - ENCRYPTED：加密（需同步上传kms_id）
  --change_image_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --change_image_param.image_id
    optional    string    body    云市场镜像ID，建议使用image_id。
  --change_image_param.image_spec_code
    optional    string    body    云市场镜像的specCode，即将停用。image_spec_code与image_id同时存在时取image_id的值，两者不可同时为空。
  --change_image_param.image_type
    optional    string    body    镜像类型。仅重建系统盘/更换镜像使用
    
    - private：私有镜像。
    - gold：公共镜像。
  --change_image_param.kms_id
    optional    string    body    密钥ID，encrypt_type为ENCRYPTED时必传。
  --change_image_param.message
    optional    string    body    下发重建系统盘任务时，给用户发送的提示信息。
  --change_image_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --delete_sub_resources_param
    optional    string    body    -
  --delete_sub_resources_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --delete_sub_resources_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --delete_sub_resources_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --delete_sub_resources_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --delete_sub_resources_param.sub_resource_type
    optional    string    body    待删除附属资源类型：DESKTOP_SHARER(桌面协同资源)。
  --extend_volume_param
    optional    string    body    -
  --extend_volume_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --extend_volume_param.desktop_pool_disk_id
    optional    string    body    需要扩容的桌面池磁盘ID。
  --extend_volume_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --extend_volume_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --extend_volume_param.new_size
    optional    integer    body    扩容后的磁盘大小，整池操作时必须大于当前桌面池模板值。
  --extend_volume_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --resize_param
    optional    string    body    -
  --resize_param.desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --resize_param.desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --resize_param.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --resize_param.mode
    optional    string    body    是否支持开机状态下执行变更规格操作。固定传值STOP_DESKTOP，如果桌面处于开机状态，会先关机再变更规格。
  --resize_param.product_id
    optional    string    body    目标规格产品ID。
  --resize_param.promotion_plan_id
    optional    string    body    促销计划ID。
  --type
    optional    string    body    下单类型。
     - ADD_VOLUME：增加磁盘
     - EXTEND_VOLUME：扩容磁盘
     - RESIZE：变更规格
     - CHANGE_IMAGE：切换镜像
     - ADD_SUB_RESOURCES：购买桌面协同资源
     - DELETE_SUB_RESOURCES：退订桌面协同资源
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateDesktopPoolChangeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDesktopPoolChangeOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateDesktopPoolChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orders.[N].order_id
    string    订单id。
  orders.[N].job_id
    string    jobId。
  orders.[N].order_status
    integer    订单状态:0:初始化; 1:待审核; 2:待退款; 3:处理中; 4:已取消; 5:已完成; 6:待支付; 7:补偿中; 8:待审批; 9:待确认; 10:待发货; 11:待收货; 12:待上门取货; 13:换新中; 14:待商家收货。
  orders.[N].result
    string    结果，SUCCESS:成功； FAIL：失败。
  orders.[N].result_code
    string    result=FAIL时，必填，表示该订单失败原因。
  orders.[N].result_msg
    string    失败信息，和result_code结对出现。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
