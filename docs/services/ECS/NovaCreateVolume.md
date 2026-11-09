# NovaCreateVolume

本接口提供创建磁盘的功能。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-volumes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume.size
    required    integer    body    卷大小。
    
    单位为GB。
  --volume.availability_zone
    optional    string    body    指定要创建卷的AZ，若指定的AZ不存在，则创卷失败，卷状态为error。当前公有云需要指定AZ创建卷。
  --volume.display_description
    optional    string    body    卷的描述。
  --volume.display_name
    optional    string    body    卷名称。
  --volume.metadata.{*}
    optional    string    body    卷的metadata数据。
  --volume.snapshot_id
    optional    string    body    快照ID，指定该参数表示创卷方式为从快照创建卷。
  --volume.volume_type
    optional    string    body    卷类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateVolume --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "volume": {
      "availability_zone": "az1.dc1",
      "display_description": "test",
      "display_name": "test",
      "metadata": {
        "{*}": "value"
      },
      "size": 10,
      "snapshot_id": "b4fb891c-c665-4478-92b0-8a7fa65a57cd",
      "volume_type": "SSD"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume.attachments.[N].device
    string    挂载目录。
  volume.attachments.[N].id
    string    挂载资源ID。
  volume.attachments.[N].serverId
    string    所属云服务器ID。
  volume.attachments.[N].volumeId
    string    挂载云磁盘ID。
  volume.availabilityZone
    string    卷所属AZ
  volume.createdAt
    string    创建卷的时间
  volume.displayDescription
    string    卷描述
  volume.displayName
    string    卷名称
  volume.id
    string    卷ID，UUID格式
  volume.metadata.{*}
    string    元数据
  volume.size
    integer    卷大小
  volume.snapshotId
    string    快照ID
  volume.status
    string    卷状态
  volume.volumeType
    string    卷类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume": {
    "attachments": [
      {}
    ],
    "availabilityZone": "az1.dc1",
    "createdAt": "2018-05-18T01:17:03.871808",
    "displayDescription": "test1",
    "displayName": "test",
    "id": "b4fb891c-c665-4478-92b0-8a7fa65a57cd",
    "metadata": {
      "resourceSpecCode": "SATA",
      "testkey": "testvalue"
    },
    "size": 1,
    "snapshotId": null,
    "status": "creating",
    "volumeType": "SATA"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
