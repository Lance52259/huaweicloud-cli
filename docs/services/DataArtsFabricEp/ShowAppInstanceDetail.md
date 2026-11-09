# ShowAppInstanceDetail

查看部署后的App实例的详情

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/apps/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例的Id
  --workspace_id
    required    string    path    Workspace的ID
```

## 请求示例

```bash
hcloud DataArtsFabricEp ShowAppInstanceDetail --cli-profile=profileName --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  visibility
    string    可见性：
     - PRIVATE：私有
     - PUBLIC：公共
     默认为PRIVATE
  source
    string    App信息
  source.id
    string    一种资源ID，32~36位的英文、数字、短横组合
  source.version_id
    string    一种资源ID，32~36位的英文、数字、短横组合
  id
    string    app Instance的ID
  name
    string    一个App Instance的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  description
    string    描述信息
  endpoint_id
    string    endpoint空间id
  status
    string    运行状态PENDING, CREATING, RUNNING, UPDATING, SUCCEEDED, FAILED, STOPPING, STOPPED, DELETING, DELETED
  create_time
    string    创建时间
  update_time
    string    更新时间
  duration
    integer    运行时长
  create_user.domain_name
    string    账户名称
  create_user.user_name
    string    用户名称
  type
    string    App的类型，可选值：
    - PGSQL_SERVICE：DWS Pay-By-Query
    - LLM_MODEL：大语言模型
    - RAY_JOB: Ray Job, 
    - PYTHON_JOB: Python Job, 
    - SPARK_JOB: Spark Job
  update_user.domain_name
    string    账户名称
  update_user.user_name
    string    用户名称
  url.name
    string    Url名称
  url.address
    string    Url地址
  url.type
    string    类型，PUBLIC为公网地址，PRIVATE为内网地址
  config.pgsql_instance_config.coordinator_resource_spec
    string    资源规格，从规格列表查询获取。
  config.pgsql_instance_config.coordinator_pod_label
    string    Coordinator的POD标签
  config.pgsql_instance_config.worker_resource_spec
    string    资源规格，从规格列表查询获取。
  config.pgsql_instance_config.worker_pod_label
    string    Worker的POD标签
  config.pgsql_instance_config.coordinator_port
    integer    Coordinator对外服务的端口
  config.pgsql_instance_config.runtime_param
    string    json格式 元数据以及data位置信息
  config.model_instance_config.resource.min
    integer    最小数
  config.model_instance_config.resource.max
    integer    最大数，最小值为1，最大值为1000。
  config.model_instance_config.resource.spec_code
    string    资源规格，从规格列表查询获取。
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "model_instance_config": {
      "resource": {
        "max": 0,
        "min": 0,
        "spec_code": "string"
      }
    },
    "pgsql_instance_config": {
      "coordinator_pod_label": "string",
      "coordinator_port": 0,
      "coordinator_resource_spec": "string",
      "runtime_param": "",
      "worker_pod_label": "string",
      "worker_resource_spec": "string"
    }
  },
  "create_time": "2023-05-30T12:24:30.401Z",
  "create_user": {
    "domain_name": "string",
    "user_name": "string"
  },
  "description": "description",
  "duration": 0,
  "endpoint_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "error_code": "lakehouse.00010003",
  "error_msg": "failed",
  "id": "0b5633ba2b904511ad514346f4d23d4b",
  "name": "serviceInstanceName1",
  "source": {
    "id": "0b5633ba2b904511ad514346f4d23d4b",
    "version_id": "0b5633ba2b904511ad514346f4d23d4b"
  },
  "status": "",
  "type": "LLM_MODEL",
  "update_time": "2023-05-30T12:24:30.401Z",
  "update_user": {
    "domain_name": "string",
    "user_name": "string"
  },
  "url": {
    "address": "string",
    "name": "string",
    "type": "PRIVATE"
  },
  "visibility": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
