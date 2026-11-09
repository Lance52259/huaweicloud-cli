# CreateEnvironment

环境是用于应用部署和运行的计算、存储、网络等基础设施的集合。Servicestage把相同VPC下的CCE集群加上多个ELB、RDS、DCS实例组合为一个环境，如：开发环境，测试环境，预生产环境，生产环境。环境内网络互通，可以按环境维度来管理资源、部署服务，减少具体基础设施运维管理的复杂性。

此API用来创建环境。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cas/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    -
  --vpc_id
    required    string    body    -
  --deploy_mode
    optional    string    body    -
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --labels.[N].key
    optional    string    body    -
  --labels.[N].value
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage CreateEnvironment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateEnvironment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "deploy_mode": "container",
    "description": "string",
    "enterprise_project_id": "string",
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "name": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage CreateEnvironment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    环境id
  project_id
    string    -
  name
    string    环境名称
  description
    string    环境描述
  enterprise_project_id
    string    企业项目id
  vpc_id
    string    虚拟私有云id
  creator
    string    创建者
  create_time
    integer    创建时间。
  update_time
    integer    更新时间。
  deploy_mode
    string    环境类型
  labels.[N].key
    string    -
  labels.[N].value
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "creator": "string",
  "deploy_mode": "container",
  "description": "string",
  "enterprise_project_id": "string",
  "id": "string",
  "labels": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "name": "string",
  "project_id": "string",
  "update_time": 0,
  "vpc_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
