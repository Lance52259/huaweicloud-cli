# UpdateDesktopPool

修改桌面池属性。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/desktop-pools/{{pool_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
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
    optional    string    body    桌面池的可用区。
  --data_volumes.[N].id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --data_volumes.[N].iops
    optional    integer    body    iops，磁盘每秒进行读写的操作次数。
  --data_volumes.[N].kms_id
    optional    string    body    kms密钥id。变更密钥时传入密钥id；如需删除密钥则传入空字符串；默认null，不变更密钥。
  --data_volumes.[N].throughput
    optional    integer    body    吞吐量，磁盘每秒成功传送的数据量，即读取和写入的数据量。
  --data_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --description
    optional    string    body    桌面池描述。
  --desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略。
  --disconnected_retention_period
    optional    integer    body    桌面断连多少分钟内，保留用户与桌面的绑定关系，超时后自动解绑。
  --enable_autoscale
    optional    boolean    body    桌面池是否开启弹性伸缩类型，为false则表示不开启弹性伸缩，为true则表示开启弹性伸缩。
  --enterprise_project_id
    optional    string    body    企业项目ID
  --in_maintenance_mode
    optional    boolean    body    是否处于管理员维护模式。
  --name
    optional    string    body    桌面池名称，桌面池名称必须保证唯一。桌面名称只允许输入中文、大写字母、小写字母、数字、中划线，长度范围为1~64。
  --ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --root_volume.id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --root_volume.iops
    optional    integer    body    iops，磁盘每秒进行读写的操作次数。
  --root_volume.kms_id
    optional    string    body    kms密钥id。变更密钥时传入密钥id；如需删除密钥则传入空字符串；默认null，不变更密钥。
  --root_volume.throughput
    optional    integer    body    吞吐量，磁盘每秒成功传送的数据量，即读取和写入的数据量。
  --root_volume.type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --security_groups.[N].id
    optional    string    body    安全组ID。
  --subnet_ids.[N]
    optional    array<string>    body    桌面池子网ID列表
  --tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --user_reset_policy.enable
    optional    boolean    body    开关
  --user_reset_policy.reset_count_per_day
    optional    integer    body    用户每天自动重试次数,重置次数每天0点刷新。
  --vpc_id
    optional    string    body    VPC ID
```

## 请求示例

1. 执行 `hcloud Workspace UpdateDesktopPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateDesktopPool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "autoscale_policy": {
      "auto_isolation_enable": true,
      "auto_isolation_max_num": 1,
      "autoscale_type": "value",
      "idle_retention_duration": 1,
      "max_auto_created": 1,
      "min_idle": 1,
      "min_retention": 1,
      "once_auto_created": 1
    },
    "availability_zone": "value",
    "data_volumes": [
      {
        "id": "value",
        "iops": 1,
        "kms_id": "value",
        "throughput": 1,
        "type": "value"
      }
    ],
    "description": "value",
    "desktop_name_policy_id": "value",
    "disconnected_retention_period": 1,
    "enable_autoscale": true,
    "enterprise_project_id": "value",
    "in_maintenance_mode": true,
    "name": "value",
    "ou_name": "value",
    "root_volume": {
      "id": "value",
      "iops": 1,
      "kms_id": "value",
      "throughput": 1,
      "type": "value"
    },
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "subnet_ids": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "user_reset_policy": {
      "enable": true,
      "reset_count_per_day": 1
    },
    "vpc_id": "value"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
