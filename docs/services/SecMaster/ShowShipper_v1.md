# ShowShipper

投递规则详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/{{shipper_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --shipper_id
    required    string    path    投递ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowShipper/v1 --cli-profile=profileName --project_id=value --shipper_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    状态码
  data.consumption_type
    integer    消费类型
  data.create_time
    integer    创建时间（时间戳）
  data.dataspace_id
    string    数据空间ID
  data.dataspace_name
    string    数据空间名称
  data.domain_id
    string    域ID
  data.id
    integer    管道ID
  data.pipe_id
    string    管道ID
  data.pipe_name
    string    管道名称
  data.project_id
    string    项目ID
  data.shipper_destination.data_param
    string    目的参数
  data.shipper_destination.data_type
    integer    数据类型
  data.shipper_destination.dataspace
    string    数据空间
  data.shipper_destination.dataspace_name
    string    数据空间名称
  data.shipper_destination.destination_info
    string    目的信息
  data.shipper_destination.id
    integer    目的ID
  data.shipper_destination.identity
    string    标识
  data.shipper_destination.pipe
    string    管道ID
  data.shipper_destination.pipe_name
    string    管道名称
  data.shipper_destination.region
    string    区域
  data.shipper_destination.type
    integer    类型
  data.shipper_destination.workspace
    string    工作空间ID
  data.shipper_destination.workspace_name
    string    工作空间名称
  data.shipper_id
    string    投递ID
  data.shipper_name
    string    投递名称
  data.shipper_source.data_type
    integer    数据类型
  data.shipper_source.dataspace
    string    数据空间
  data.shipper_source.dataspace_name
    string    数据空间名称
  data.shipper_source.id
    integer    源ID
  data.shipper_source.identity
    string    标识
  data.shipper_source.pipe
    string    管道ID
  data.shipper_source.pipe_name
    string    管道名称
  data.shipper_source.region
    string    区域
  data.shipper_source.type
    integer    类型
  data.shipper_source.workspace
    string    工作空间ID
  data.shipper_source.workspace_name
    string    工作空间名称
  data.status
    integer    状态
  data.update_time
    integer    更新时间（时间戳）
  data.version
    string    版本
  data.workspace_id
    string    工作空间ID
  data.workspace_name
    string    工作空间名称
  msg
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "consumption_type": 0,
    "create_time": 1758006480427,
    "domain_id": "f9d7bacbfd2c49e892532ba3f62ab75d",
    "id": 1297,
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "shipper_destination": {
      "data_param": "{\"group_id\":\"83e8f406-0479-4d6a-8b4a-f782df6def3c\",\"group_name\":\"lts-group-test\",\"stream_id\":\"7d8aba20-0c9c-449e-8e42-2d8e2bd082d0\",\"stream_name\":\"lts-topic-test\"}",
      "data_type": 3,
      "destination_info": "lts-group-test/lts-topic-test",
      "id": 2596,
      "identity": "lts-strategy",
      "region": "test_region",
      "type": 1
    },
    "shipper_id": "e46287fc-f919-4db9-b795-9837d6dfc256",
    "shipper_name": "eeeee",
    "shipper_source": {
      "data_type": 0,
      "id": 2595,
      "identity": "lts-strategy",
      "region": "test_region",
      "type": 0,
      "workspace": "f44065f5-557b-4376-ae02-8c65ef1960f4",
      "workspace_name": "test_workspace"
    },
    "status": 0,
    "update_time": 1767940257585,
    "version": "v2",
    "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4",
    "workspace_name": "test_workspace"
  },
  "msg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
