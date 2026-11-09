# UpdateWorkSpaceOld

修改工作空间

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/{{instance_id}}/workspace/{{workspace_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DataArts Studio实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --workspace_id
    required    string    path    工作空间ID
  --name
    required    string    body    工作空间名称
  --bad_record_location_name
    optional    string    body    DLI脏数据OBS路径
  --description
    optional    string    body    工作空间描述
  --eps_id
    optional    string    body    企业项目ID
  --job_log_location_name
    optional    string    body    作业日志OBS路径
  --mode
    optional    string    body    工作空间模式。0：简易模式；1：企业模式
  --status
    optional    string    body    工作空间状态。0：正常；5：冻结
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bad_record_location_name": "string",
    "description": "string",
    "eps_id": "string",
    "job_log_location_name": "string",
    "mode": "string",
    "name": "string",
    "status": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
