# CreateCluster

创建集群接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言。
  --cluster.name
    required    string    body    集群名称
  --cluster.vpcId
    required    string    body    指定虚拟私有云ID，用于集群网络配置
  --auto_remind
    optional    boolean    body    选择是否开启消息通知。开启后，支持配置5个手机号码或邮箱，作业（目前仅支持表/文件迁移的作业）失败时、EIP异常时会发送短信或邮件通知用户
  --cluster.datastore.type
    optional    string    body    类型，一般为cdm。
  --cluster.datastore.version
    optional    string    body    集群版本。
  --cluster.extended_properties.resourceId
    optional    string    body    资源ID。
  --cluster.extended_properties.trial
    optional    string    body    是否是试用集群。
  --cluster.extended_properties.workSpaceId
    optional    string    body    工作空间ID。
  --cluster.instances.[N].availability_zone
    optional    string    body    集群的可用分区
  --cluster.instances.[N].flavorRef
    optional    string    body    实例规格：
    - a79fd5ae-1833-448a-88e8-3ea2b913e1f6：表示cdm.small规格，2核CPU、4G内存的虚拟机。适合PoC验证和开发测试。
    - fb8fe666-6734-4b11-bc6c-43d11db3c745：表示cdm.medium规格，4核CPU、8G内存的虚拟机适合单张表规模<1000万条的场景。
    - 5ddb1071-c5d7-40e0-a874-8a032e81a697：表示cdm.large规格，8核CPU、16G内存的虚拟机。适合单张表规模≥1000万条的场景。
    - 6ddb1072-c5d7-40e0-a874-8a032e81a698：表示cdm.xlarge规格，16核CPU、32G内存的虚拟机。需要10GE高速带宽进行TB以上的数据量迁移时使用
  --cluster.instances.[N].nics.[N].net-id
    optional    string    body    子网ID
  --cluster.instances.[N].nics.[N].securityGroupId
    optional    string    body    安全组ID
  --cluster.instances.[N].type
    optional    string    body    节点类型，当前只有“cdm”一种类型
  --cluster.isAutoOff
    optional    boolean    body    选择是否启用自动关机功能，自动关机功能和定时开关机功能不可同时开启。如果选择自动关机，则当集群中无作业运行且无定时作业时，等待15分钟后集群将自动关机来帮您节约成本
  --cluster.isScheduleBootOff
    optional    boolean    body    选择是否启用定时开关机功能。定时开关机功能和自动关机功能不可同时开启
  --cluster.scheduleBootTime
    optional    string    body    定时开机的时间，CDM集群会在每天这个时间开机
  --cluster.scheduleOffTime
    optional    string    body    定时关机的时间，定时关机时系统不会等待未完成的作业执行完成
  --cluster.sys_tags.[N].key
    optional    string    body    该值目前固定为“_sys_enterprise_project_id”
  --cluster.sys_tags.[N].value
    optional    string    body    企业项目ID
  --email
    optional    string    body    接收消息通知的邮箱
  --phone_num
    optional    string    body    接收消息通知的手机号码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDM CreateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM CreateCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_remind": false,
    "cluster": {
      "datastore": {
        "type": "string",
        "version": "string"
      },
      "extended_properties": {
        "resourceId": "string",
        "trial": "string",
        "workSpaceId": "string"
      },
      "instances": [
        {
          "availability_zone": "cn-north-1b",
          "flavorRef": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
          "nics": [
            {
              "net-id": "2d120298-6130-44d4-a438-454912fff901",
              "securityGroupId": "c37852d2-2d12-41cb-af47-65c80e995c80"
            }
          ],
          "type": "cdm"
        }
      ],
      "isAutoOff": false,
      "isScheduleBootOff": false,
      "name": "cdm-ab82",
      "scheduleBootTime": "",
      "scheduleOffTime": "",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "1ce45885-4033-40d2-bdde-d4dbaceb387d"
        }
      ],
      "vpcId": "67c06084-2212-4242-bcd4-d2144c2385a9"
    },
    "email": "123@huawei.com",
    "phone_num": "138xxxx8888"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDM CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  name
    string    集群名称
  id
    string    集群ID
  task.id
    string    任务id
  task.name
    string    任务名称
  datastore.type
    string    类型，一般为cdm。
  datastore.version
    string    集群版本。
  instances.[N].id
    string    节点的虚拟机ID。
  instances.[N].name
    string    节点的虚拟机名称。
  instances.[N].type
    string    节点类型，只支持一种类型“cdm”。
  instances.[N].shard_id
    string    分片ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "datastore": {
    "type": "cdm",
    "version": "2.9.1.100"
  },
  "id": "befc862c-9286-46a0-a1d6-300d98b63aad",
  "instances": [
    {
      "id": "b2672e7d-2faf-423f-96bb-0664cd743cfd",
      "name": "cdm-4ef213-cdm-dn-1-1",
      "shard_id": "dn-1",
      "type": "cdm"
    }
  ],
  "name": "cdm-4ef213",
  "task": {
    "id": "2c9080047f1b1185017f1ef6ad0500ac",
    "name": "rdsCreateBackupJob"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
