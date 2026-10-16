# UpdateModule

用户通过Console接口修改指定边缘节点上指定边缘模块

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/modules/{{module_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --module_id
    required    string    path    边缘模块ID
  --app_version
    optional    string    body    边缘应用版本
  --container_settings.configs.container_port_list.[N].container_port
    optional    integer    body    构成一对映射的容器端口
  --container_settings.configs.container_port_list.[N].host_ip
    optional    string    body    对应网卡地址
  --container_settings.configs.container_port_list.[N].host_port
    optional    integer    body    构成一对映射的物理机对应网卡端口
  --container_settings.custom_envs
    optional    object    body    自定义环境变量
  --container_settings.extra_hosts
    optional    object    body    域名解析配置集合。示例：[{"hostname":"endpoint","ip":"127.0.0.1"}]
  --desired_state
    optional    string    body    模块期望状态: RUNNING(升级后期望模块运行)，STOPPED(升级后期望模块停止)，空值默认继承升级前模块期望状态
  --force_upgrade
    optional    boolean    body    是否强制升级
  --module_name
    optional    string    body    边缘模块名称
```

## 请求示例

1. 执行 `hcloud IoTEdge UpdateModule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateModule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_version": "value",
    "container_settings": {
      "configs": {
        "container_port_list": [
          {
            "container_port": 1,
            "host_ip": "value",
            "host_port": 1
          }
        ]
      },
      "custom_envs": "value",
      "extra_hosts": "value"
    },
    "desired_state": "value",
    "force_upgrade": true,
    "module_name": "value"
  },
  "path": {
    "edge_node_id": "value",
    "module_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge UpdateModule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  edge_app_id
    string    应用ID
  app_version
    string    应用版本
  state
    string    模块运行状态
  liveness_state
    string    模块健康状态
  control_status
    string    模块管控状态
  node_id
    string    边缘节点（同deviceID）ID
  module_name
    string    模块名称
  module_id
    string    模块ID
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  app_type
    string    应用类型
  function_type
    string    功能类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_type": "SYSTEM_REQUIRED",
  "app_version": "1.1.0",
  "control_status": "0000000000000000",
  "create_time": "2020-05-28T11:31:29.740Z",
  "edge_app_id": "test-app",
  "function_type": "DATA_PROCESSING",
  "module_id": "test-module-id",
  "module_name": "edge_module",
  "node_id": "test-node",
  "state": "RUNNING",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
