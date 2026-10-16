# CreateTakeOverTask

通过存量托管的方式，将已存储在OBS桶中的音视频文件同步到点播服务。

OBS托管方式分为增量托管和存量托管，增量托管暂只支持通过视频点播控制台配置，配置后，若OBS有新增音视频文件，则会自动同步到点播服务中，具体请参见[增量托管](https://support.huaweicloud.com/usermanual-vod/vod010032.html)。两个托管方式都需要先将对应的OBS桶授权给点播服务，具体请参见[桶授权](https://support.huaweicloud.com/usermanual-vod/vod010031.html)。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/asset/obs/host/stock/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    body    源桶名。
  --object
    required    string    body    源目录名或源文件名。
  --host_type
    optional    integer    body    表示音视频处理后生成的媒资文件所存储的位置类型。
    
    取值如下所示：
    - 0：表示存储到点播桶。
    - 1：表示存储在租户桶。
    - 2：表示存储到租户桶，并且存储路径与源文件一致。
  --output_bucket
    optional    string    body    输出桶名，host_type为1时必选
  --output_path
    optional    string    body    输出路径名，host_type为1时必选
  --suffix.[N]
    optional    array<string>    body    批量托管时的文件后缀名列表。不传或传空值时，表示托管所有音视频文件，不进行后缀名过滤。
  --template_group_name
    optional    string    body    转码模板组名称。
    
    若不为空，则使用指定的转码模板对上传的音视频进行转码，您可以在视频点播控制台配置转码模板，具体请参见转码设置。
    
    >
    若同时设置了“**template_group_name**”和“**workflow_name**”字段，则“**template_group_name**”字段生效。
  --workflow_name
    optional    string    body    工作流名称。
    
    若不为空，则使用指定的工作流对上传的音视频进行处理，您可以在视频点播控制台配置工作流，具体请参见[工作流设置](https://support.huaweicloud.com/usermanual-vod/vod010041.html)。
```

## 请求示例

1. 执行 `hcloud VOD CreateTakeOverTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateTakeOverTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket": "value",
    "host_type": 1,
    "object": "value",
    "output_bucket": "value",
    "output_path": "value",
    "suffix": [
      {}
    ],
    "template_group_name": "value",
    "workflow_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateTakeOverTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "456"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
