# CinderAttachVolume

该接口只会改变云硬盘的状态（“available”变为“in-use”）。
注意：
由于兼容性原因导致存在该接口，目前已经废弃。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST 04 /v2/{{project_id}}/volumes/{{volume_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --os-attach.instance_uuid
    required    string    body    挂载的主机uuid。
  --os-attach.mountpoint
    required    string    body    挂载点。
  --os-attach.host_name
    optional    string    body    挂载的主机名。最大支持255个字节。
  --os-attach.mode
    optional    string    body    挂载模式，只支持可读可写rw模式和只读ro模式。
```

## 请求示例

1. 执行 `hcloud EVS CinderAttachVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderAttachVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "os-attach": {
      "host_name": "value",
      "instance_uuid": "value",
      "mode": "value",
      "mountpoint": "value"
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS CinderAttachVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  
    string    没有响应内容
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
