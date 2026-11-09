# CreateDesktopPool

创建桌面池，可将此桌面池分配给用户、用户组，用户登录时会绑定其中一个桌面。
注:需通过开通委托功能接口先对云服务进行授权才可以使用该功能

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    body    镜像ID，用于私有镜像创建桌面场景，配合product_id使用。
  --image_type
    required    string    body    镜像类型。默认值为private。
    
    - private：私有镜像。
    - gold：公共镜像。
  --name
    required    string    body    桌面池名称，桌面池名称必须保证唯一。桌面名称只允许输入中文、大写字母、小写字母、数字、中划线，长度范围为1~64。
  --product_id
    required    string    body    套餐ID。
  --root_volume.size
    required    integer    body    磁盘容量，单位GB。
  --root_volume.type
    required    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --size
    required    integer    body    桌面池大小：当前桌面池要创建多少台桌面。
  --subnet_ids.[N]
    required    array<string>    body    创建桌面使用的子网ID。
  --type
    required    string    body    桌面池类型，DYNAMIC：动态池，STATIC：静态池。
  --authorized_objects.[N].created_at
    optional    string    body    创建时间。
  --authorized_objects.[N].domain
    optional    string    body    用户/用户组所属域名。
  --authorized_objects.[N].object_id
    optional    string    body    用户/用户组id。
  --authorized_objects.[N].object_name
    optional    string    body    用户/用户组名称。
  --authorized_objects.[N].object_type
    optional    string    body    绑定对象类型枚举。
    
    - USER：用户
    - USER_GROUP：用户组
  --authorized_objects.[N].user_group
    optional    string    body    桌面用户所属的用户权限组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --autoscale_policy.auto_isolation_enable
    optional    boolean    body    自动故障隔离开关。
  --autoscale_policy.auto_isolation_max_num
    optional    integer    body    自动隔离桌面数量上限，默认上限1000。
  --autoscale_policy.autoscale_type
    optional    string    body    弹性伸缩类型，ACCESS_CREATED：接入时创建，AUTO_CREATED：弹性伸缩。
  --autoscale_policy.idle_retention_duration
    optional    integer    body    空闲桌面保留时长（分钟）。
  --autoscale_policy.max_auto_created
    optional    integer    body    最大自动创建桌面数。
  --autoscale_policy.min_idle
    optional    integer    body    预留空闲桌面数。
  --autoscale_policy.min_retention
    optional    integer    body    最小桌面数。
  --autoscale_policy.once_auto_created
    optional    integer    body    一次自动创建桌面的数量(已弃用)。
  --availability_zone
    optional    string    body    可用分区。将桌面创建到指定的可用分区。
  --data_volumes.[N].id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --data_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --data_volumes.[N].kms_id
    optional    string    body    kms密钥Id
  --data_volumes.[N].resource_spec_code
    optional    string    body    规格。
  --data_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。
  --data_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --data_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --description
    optional    string    body    桌面池描述。
  --desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略。
  --disconnected_retention_period
    optional    integer    body    动态池桌面断连多少分钟内，保留用户与桌面的绑定关系，超时后自动解绑。
  --domain
    optional    string    body    桌面分配的域。
  --enable_autoscale
    optional    boolean    body    桌面池是否开启弹性伸缩类型，为false则表示不开启弹性伸缩，为true则表示开启弹性伸缩。
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --flavor_id
    optional    string    body    产品规格ID。
  --ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --root_volume.id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --root_volume.iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --root_volume.kms_id
    optional    string    body    kms密钥Id
  --root_volume.resource_spec_code
    optional    string    body    规格。
  --root_volume.throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --security_groups.[N].id
    optional    string    body    安全组ID。
  --tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --user_reset_policy.enable
    optional    boolean    body    开关
  --user_reset_policy.reset_count_per_day
    optional    integer    body    用户每天自动重试次数,重置次数每天0点刷新。
  --vpc_id
    optional    string    body    创建桌面时的VPC ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateDesktopPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDesktopPool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorized_objects": [
      {
        "created_at": "string",
        "domain": "string",
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER",
        "user_group": "string"
      }
    ],
    "autoscale_policy": {
      "auto_isolation_enable": true,
      "auto_isolation_max_num": 0,
      "autoscale_type": "ACCESS_CREATED",
      "idle_retention_duration": 0,
      "max_auto_created": 0,
      "min_idle": 0,
      "min_retention": 0,
      "once_auto_created": 0
    },
    "availability_zone": "string",
    "data_volumes": [
      {
        "id": "string",
        "iops": 0,
        "kms_id": "string",
        "resource_spec_code": "string",
        "size": 0,
        "throughput": 0,
        "type": "string"
      }
    ],
    "description": "string",
    "desktop_name_policy_id": "string",
    "disconnected_retention_period": 0,
    "domain": "string",
    "enable_autoscale": true,
    "enterprise_project_id": "string",
    "flavor_id": "string",
    "image_id": "string",
    "image_type": "string",
    "name": "string",
    "ou_name": "string",
    "product_id": "string",
    "root_volume": {
      "id": "string",
      "iops": 0,
      "kms_id": "string",
      "resource_spec_code": "string",
      "size": 0,
      "throughput": 0,
      "type": "string"
    },
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "size": 0,
    "subnet_ids": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "DYNAMIC",
    "user_reset_policy": {
      "enable": true,
      "reset_count_per_day": 0
    },
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建云桌面总任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3979904c-7beb-4f34-835f-2fa989a5550a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
