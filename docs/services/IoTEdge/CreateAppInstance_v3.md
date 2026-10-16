# CreateAppInstance

应用服务器可调用此接口创建应用实例。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clusters/{{cluster_id}}/app-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    边缘集群ID
  --app_id
    required    string    body    应用ID
  --app_version
    required    string    body    应用版本
  --id
    required    string    body    应用实例ID
  --namespace
    optional    string    body    边缘集群命名空间
  --values
    optional    object    body    应用实例chart配置
```

## 请求示例

1. 执行 `hcloud IoTEdge CreateAppInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateAppInstance/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_id": "value",
    "app_version": "value",
    "id": "value",
    "namespace": "value",
    "values": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge CreateAppInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    应用实例ID
  namespace
    string    边缘集群命名空间
  version
    string    应用实例版本
  app_id
    string    应用ID
  app_version
    string    应用版本
  status
    string    应用实例状态
  status_description
    string    状态描述
  values
    object    应用实例chart配置
  create_time
    string    创建时间
  update_time
    string    最后一次更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "string",
  "app_version": "string",
  "create_time": "string",
  "id": "string",
  "namespace": "string",
  "status": "string",
  "status_description": "string",
  "update_time": "string",
  "values": {},
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
