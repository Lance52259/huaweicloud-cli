# CreateShipper

创建数据投递

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster CreateShipper/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateShipper/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "consumption_type": 1,
    "dataspace_id": "value",
    "dataspace_name": "value",
    "domain_id": "value",
    "pipe_id": "value",
    "pipe_name": "value",
    "project_id": "value",
    "shipper_destination": {
      "data_param": "value",
      "destination_dataspace": "value",
      "destination_dataspace_name": "value",
      "destination_identity_role": "value",
      "destination_pipe": "value",
      "destination_pipe_name": "value",
      "destination_region": "value",
      "destination_shipper_type": 1,
      "destination_table": "value",
      "destination_table_name": "value",
      "destination_workspace": "value",
      "destination_workspace_name": "value"
    },
    "shipper_name": "value",
    "shipper_source": {
      "region": "value",
      "source_dataspace": "value",
      "source_dataspace_name": "value",
      "source_identity_role": "value",
      "source_pipe": "value",
      "source_pipe_name": "value",
      "source_table": "value",
      "source_table_name": "value",
      "source_type": 1,
      "source_workspace": "value",
      "source_workspace_name": "value"
    },
    "version": "value",
    "workspace_id": "value",
    "workspace_name": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateShipper/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
