# NovaAttachVolume

弹性云服务器挂载磁盘。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/servers/{{server_id}}/os-volume_attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --volumeAttachment.volumeId
    required    string    body    待挂载磁盘的磁盘ID，UUID格式。
  --volumeAttachment.device
    optional    string    body    磁盘挂载点，如/dev/sda，/dev/sdb。
    
    新增加的磁盘挂载点不能和已有的磁盘挂载点相同。
    
    需要根据已有设备名称顺序指定，否则由系统自动生成。
    
    说明：
    VBD磁盘挂载点只支持从/dev/vdb到/dev/vdx，建议按英文字母顺序进行挂载，否则可能出现云服务器中磁盘盘符错乱的情况。
```

## 请求示例

```bash
hcloud ECS NovaAttachVolume --cli-profile=profileName --project_id=value --server_id=value --volumeAttachment.volumeId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumeAttachment.device
    string    挂载目录。
  volumeAttachment.id
    string    挂载资源ID。
  volumeAttachment.serverId
    string    所属云服务器ID。
  volumeAttachment.volumeId
    string    挂载云磁盘ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumeAttachment": {
    "device": "/dev/sdd",
    "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
    "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
    "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
