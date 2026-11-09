# CreateAndUpdateExportConfig

配置导出参数

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/exports/configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --max_storage_days
    required    integer    body    导出文件在OBS的最大存储时间
  --obs_bucket_name
    required    string    body    OBS桶名
  --obs_endpoint
    required    string    body    OBS终端节点
  --obs_path_prefix
    required    string    body    OBS前缀路径
  --service_type
    required    string    body    服务类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight CreateAndUpdateExportConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight CreateAndUpdateExportConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "max_storage_days": 1,
    "obs_bucket_name": "test-obs",
    "obs_endpoint": "obs.cn-north-7.ulanqab.huawei.com",
    "obs_path_prefix": "/dataArts-insight",
    "service_type": "obs"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight CreateAndUpdateExportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
