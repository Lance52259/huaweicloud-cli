# UpdateEdgeApplicationVersionState

更新应用版本状态

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-apps/{{edge_app_id}}/versions/{{version}}/state`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    path    应用ID，应用唯一标识。
  --version
    required    string    path    应用版本,应用内版本唯一。
  --state
    optional    string    body    应用版本状态
```

## 请求示例

```bash
hcloud IoTEdge UpdateEdgeApplicationVersionState/v2 --cli-profile=profileName --project_id=value --edge_app_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  edge_app_id
    string    应用ID
  name
    string    应用名称
  version
    string    应用名称
  sdk_version
    string    应用集成的边缘SDK版本
  description
    string    应用描述
  deploy_type
    string    部署类型docker|process
  deploy_multi_instance
    boolean    是否允许部署多实例
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  state
    string    应用版本状态
  arch.[N]
    array<string>    架构
  publish_time
    string    发布时间
  off_shelf_time
    string    下线时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arch": [
    "string"
  ],
  "create_time": "2020-05-28T11:31:29.740Z",
  "deploy_multi_instance": false,
  "deploy_type": "string",
  "description": "this is a test app",
  "edge_app_id": "test-app",
  "name": "string",
  "off_shelf_time": "2020-05-28T11:31:29.740Z",
  "publish_time": "2020-05-28T11:31:29.740Z",
  "sdk_version": "string",
  "state": "PUBLISHED",
  "update_time": "2020-05-28T11:31:29.740Z",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
