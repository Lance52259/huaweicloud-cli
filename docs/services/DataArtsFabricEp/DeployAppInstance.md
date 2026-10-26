# DeployAppInstance

部署一个App实例

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/apps/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --AppInstanceInput
    required    object    body    -
  --endpoint_id
    required    string    body    endpoint空间id
  --name
    required    string    body    一个App Instance的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --source.id
    required    string    body    一种资源ID，32~36位的英文、数字、短横组合
  --config.model_instance_config.resource
    optional    object    body    -
  --config.model_instance_config.resource.max
    optional    integer    body    最大数，最小值为1，最大值为1000。
  --config.model_instance_config.resource.min
    optional    integer    body    最小数
  --config.model_instance_config.resource.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --config.pgsql_instance_config.coordinator_pod_label
    optional    string    body    Coordinator的POD标签
  --config.pgsql_instance_config.coordinator_port
    optional    integer    body    Coordinator对外服务的端口
  --config.pgsql_instance_config.coordinator_resource_spec
    optional    string    body    资源规格，从规格列表查询获取。
  --config.pgsql_instance_config.runtime_param
    optional    string    body    json格式 元数据以及data位置信息
  --config.pgsql_instance_config.worker_pod_label
    optional    string    body    Worker的POD标签
  --config.pgsql_instance_config.worker_resource_spec
    optional    string    body    资源规格，从规格列表查询获取。
  --description
    optional    string    body    描述信息
  --source.version_id
    optional    string    body    一种资源ID，32~36位的英文、数字、短横组合
  --visibility
    optional    string    body    可见性：
     - PRIVATE：私有
     - PUBLIC：公共
     默认为PRIVATE
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp DeployAppInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp DeployAppInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "AppInstanceInput": "value",
    "config": {
      "model_instance_config": {
        "resource": {
          "max": 1,
          "min": 1,
          "spec_code": "value"
        }
      },
      "pgsql_instance_config": {
        "coordinator_pod_label": "value",
        "coordinator_port": 1,
        "coordinator_resource_spec": "value",
        "runtime_param": "value",
        "worker_pod_label": "value",
        "worker_resource_spec": "value"
      }
    },
    "description": "value",
    "endpoint_id": "value",
    "name": "value",
    "source": {
      "id": "value",
      "version_id": "value"
    },
    "visibility": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp DeployAppInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
