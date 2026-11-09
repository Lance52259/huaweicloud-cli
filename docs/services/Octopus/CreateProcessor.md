# CreateProcessor

创建算子

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/processors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config
    required    string    body    算子配置
  --config.command
    required    string    body    启动命令
  --image_repo_id
    required    integer    body    镜像仓库id，通过“获取镜像仓库列表”接口获取
  --image_version
    required    integer    body    镜像仓库版本号，通过“获取镜像仓库版本列表”接口获取
  --name
    required    string    body    名称
  --output_type
    required    string    body    输出类型
  --visibility
    required    string    body    可见范围
  --workspace_id
    required    string    body    工作空间id
  --description
    optional    string    body    描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateProcessor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateProcessor --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": {
      "command": "string"
    },
    "description": "string",
    "image_repo_id": 0,
    "image_version": 0,
    "name": "string",
    "output_type": "DATA_MARK(数据标记)",
    "visibility": "PRIVATE(私有)",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateProcessor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  payload
    string    实际返回信息
  payload.item
    integer    资源id
  meta_info
    string    元数据
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
