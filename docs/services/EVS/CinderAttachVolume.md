# CinderAttachVolume

该接口只会改变云硬盘的状态（“available”变为“in-use”）。
注意：
由于兼容性原因导致存在该接口，目前已经废弃。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST 04 /v2/{{project_id}}/volumes/{{volume_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud EVS CinderAttachVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderAttachVolume --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "os-attach": {
      "host_name": "string",
      "instance_uuid": "string",
      "mode": "string",
      "mountpoint": "string"
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EVS CinderAttachVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
