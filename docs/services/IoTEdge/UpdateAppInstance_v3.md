# UpdateAppInstance

应用服务器可调用此接口更新应用实例。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/clusters/{{cluster_id}}/app-instances/{{app_instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_instance_id
    required    string    path    应用实例ID
  --cluster_id
    required    string    path    边缘集群ID
  --action
    required    string    body    动作类型
  --app_version
    optional    string    body    升级的目标版本号，动作类型为upgrade时必填
  --namespace
    optional    string    body    命名空间，应用实例部署于非默认命名空间(default)时必填
  --rollback_version
    optional    string    body    回退的目标版本号，动作类型为rollback时必填
  --values
    optional    object    body    应用实例chart配置，动作类型为upgrade时必填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge UpdateAppInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateAppInstance/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "app_version": "value",
    "namespace": "value",
    "rollback_version": "value",
    "values": "value"
  },
  "path": {
    "app_instance_id": "value",
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge UpdateAppInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
