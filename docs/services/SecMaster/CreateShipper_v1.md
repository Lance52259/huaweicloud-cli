# CreateShipper

创建数据投递

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --consumption_type
    optional    integer    body    消费类型，0-实时 1-调度
  --dataspace_id
    optional    string    body    数据空间ID
  --dataspace_name
    optional    string    body    数据空间名称
  --domain_id
    optional    string    body    租户ID
  --pipe_id
    optional    string    body    管道ID
  --pipe_name
    optional    string    body    管道名称
  --project_id
    optional    string    body    项目ID
  --shipper_destination.data_param
    optional    string    body    数据参数
  --shipper_destination.destination_dataspace
    optional    string    body    目标数据空间ID
  --shipper_destination.destination_dataspace_name
    optional    string    body    目标数据空间名称
  --shipper_destination.destination_identity_role
    optional    string    body    目标身份角色
  --shipper_destination.destination_pipe
    optional    string    body    目标管道ID
  --shipper_destination.destination_pipe_name
    optional    string    body    目标管道名称
  --shipper_destination.destination_region
    optional    string    body    目标区域信息
  --shipper_destination.destination_shipper_type
    optional    integer    body    目标投递类型
  --shipper_destination.destination_table
    optional    string    body    目标表ID
  --shipper_destination.destination_table_name
    optional    string    body    目标表名称
  --shipper_destination.destination_workspace
    optional    string    body    目标工作空间ID
  --shipper_destination.destination_workspace_name
    optional    string    body    目标工作空间名称
  --shipper_name
    optional    string    body    投递名称
  --shipper_source.region
    optional    string    body    区域信息
  --shipper_source.source_dataspace
    optional    string    body    源数据空间ID
  --shipper_source.source_dataspace_name
    optional    string    body    源数据空间名称
  --shipper_source.source_identity_role
    optional    string    body    源身份角色
  --shipper_source.source_pipe
    optional    string    body    源管道ID
  --shipper_source.source_pipe_name
    optional    string    body    源管道名称
  --shipper_source.source_table
    optional    string    body    源表ID
  --shipper_source.source_table_name
    optional    string    body    源表名称
  --shipper_source.source_type
    optional    integer    body    源类型
  --shipper_source.source_workspace
    optional    string    body    源工作空间ID
  --shipper_source.source_workspace_name
    optional    string    body    源工作空间名称
  --version
    optional    string    body    版本信息
  --workspace_id
    optional    string    body    工作空间ID
  --workspace_name
    optional    string    body    工作空间名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateShipper/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateShipper/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "consumption_type": 0,
    "dataspace_id": "string",
    "dataspace_name": "string",
    "domain_id": "string",
    "pipe_id": "string",
    "pipe_name": "string",
    "project_id": "string",
    "shipper_destination": {
      "data_param": "string",
      "destination_dataspace": "string",
      "destination_dataspace_name": "string",
      "destination_identity_role": "string",
      "destination_pipe": "string",
      "destination_pipe_name": "string",
      "destination_region": "string",
      "destination_shipper_type": 0,
      "destination_table": "string",
      "destination_table_name": "string",
      "destination_workspace": "string",
      "destination_workspace_name": "string"
    },
    "shipper_name": "string",
    "shipper_source": {
      "region": "string",
      "source_dataspace": "string",
      "source_dataspace_name": "string",
      "source_identity_role": "string",
      "source_pipe": "string",
      "source_pipe_name": "string",
      "source_table": "string",
      "source_table_name": "string",
      "source_type": 0,
      "source_workspace": "string",
      "source_workspace_name": "string"
    },
    "version": "string",
    "workspace_id": "string",
    "workspace_name": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateShipper/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  data
    integer    返回的数据
  msg
    string    返回的状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
