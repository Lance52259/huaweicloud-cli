# NovaListVolumesDetails

本接口提供查询卷详细信息的功能。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/os-volumes/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ECS NovaListVolumesDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumes.[N].attachments.[N].device
    string    挂载目录。
  volumes.[N].attachments.[N].id
    string    挂载资源ID。
  volumes.[N].attachments.[N].serverId
    string    所属云服务器ID。
  volumes.[N].attachments.[N].volumeId
    string    挂载云磁盘ID。
  volumes.[N].availabilityZone
    string    卷所属AZ
  volumes.[N].createdAt
    string    创建卷的时间
  volumes.[N].displayDescription
    string    卷描述
  volumes.[N].displayName
    string    卷名称
  volumes.[N].id
    string    卷ID，UUID格式
  volumes.[N].metadata.{*}
    string    元数据
  volumes.[N].size
    integer    卷大小
  volumes.[N].snapshotId
    string    快照ID
  volumes.[N].status
    string    卷状态
  volumes.[N].volumeType
    string    卷类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumes": [
    {
      "attachments": [
        {}
      ],
      "availabilityZone": "nova",
      "createdAt": "2016-05-20T07:57:56.299000",
      "displayDescription": null,
      "displayName": "test",
      "id": "70b14513-faad-4646-b7ab-a065cef282b4",
      "metadata": {},
      "size": 1,
      "snapshotId": null,
      "status": "available",
      "volumeType": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
