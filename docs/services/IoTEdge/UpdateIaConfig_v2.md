# UpdateIaConfig

创建&更新南向3rdIA配置项信息

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{node_id}}/ias/{{ia_id}}/configs/{{config_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    配置ID
  --ia_id
    required    string    path    边侧第三方应用的模块ID
  --node_id
    required    string    path    边缘节点ID
  --name
    required    string    body    配置项名称
  --value
    required    string    body    配置项详情，长度2MB以内
  --description
    optional    string    body    配置项描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge UpdateIaConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateIaConfig/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "这是一个配置项",
    "name": "配置项1",
    "value": "配置项详情1"
  },
  "path": {
    "config_id": "value",
    "ia_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge UpdateIaConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    配置ID
  name
    string    配置项名称
  value
    string    配置项详情
  description
    string    配置项描述
  version
    integer    版本号
  state
    string    下发状态
  create_time
    string    创建时间
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-05-28T11:31:29.740Z",
  "description": "这是一个配置项",
  "id": "config1",
  "name": "配置项1",
  "state": "SUCCESS",
  "update_time": "2020-05-28T11:31:29.740Z",
  "value": "配置项详情1",
  "version": 1603694409089
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
