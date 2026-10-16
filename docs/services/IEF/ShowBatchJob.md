# ShowBatchJob

查询批量处理作业详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/productmgr/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --job_id
    required    string    path    批量处理作业ID
```

## 请求示例

```bash
hcloud IEF ShowBatchJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    批量处理作业ID
  job_name
    string    批量处理作业名称
  job_type
    string    批量作业类型，支持以下选项： - node_upgrade： 节点升级 - deployment_deploy：应用部署 - deployment_upgrade：应用升级
  description
    string    描述
  created_at
    integer    创建时间戳
  status
    string    执行状态
  task_total_count
    integer    任务总数
  task_failed_count
    integer    任务项执行成功数
  task_success_count
    integer    任务项执行失败数
  target_type
    string    批量作业对象类型，支持如下选项： - node：边缘节点 - node_group：边缘节点组 - deployment：边缘应用
  task_data
    string    批量作业内容，仅在批量应用部署和批量应用升级时需要填写，填入的内容为：使用json结构体编写的创建应用部署接口请求体deployment参数，并将其转换为字符串
  tasks.[N].task_id
    string    任务项ID
  tasks.[N].task_name
    string    任务项名称
  tasks.[N].status
    string    任务项状态
  tasks.[N].reason
    string    任务项失败的原因
  tasks.[N].created_at
    integer    创建时间戳
  tasks.[N].target_id
    string    批量处理对象ID
  tasks.[N].extension_info.[N].key
    string    属性名，可填：node_name
  tasks.[N].extension_info.[N].value
    string    属性值
  targets.[N].extension_info.[N].key
    string    属性名，可填：node_name
  targets.[N].extension_info.[N].value
    string    属性值
  targets.[N].target_id
    string    批量处理对象ID
  status_last_updated_at
    integer    状态更新时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1667218308,
  "description": "",
  "job_id": "66273c66-f72e-4607-8769-3663d255fb83",
  "job_name": "aaa",
  "job_type": "deployment_deploy",
  "status": "Successful",
  "status_last_updated_at": 1667218329,
  "target_type": "node",
  "targets": [
    {
      "extension_info": [
        {
          "key": "node_name",
          "value": "test1"
        }
      ],
      "target_id": "72eb5df1-295b-41f6-baed-d1a56728b0e0"
    },
    {
      "extension_info": [
        {
          "key": "node_name",
          "value": "test2"
        }
      ],
      "target_id": "b1c0e722-ee98-4ae3-9224-881224cb32c9"
    }
  ],
  "task_data": "{\"deployment\":{\"replicas\":1,\"template\":{\"configs\":{\"host_network\":false,\"restart_policy\":\"Always\",\"host_pid\":false},\"containers\":[{\"name\":\"container-06fefd36\",\"version\":\"latest\",\"image_url\":\"sample:latest\",\"envs\":[],\"volumes\":[],\"resources\":{\"limits\":{\"cpu\":\"0.25\",\"memory\":\"512\"},\"requests\":{\"cpu\":\"0.25\",\"memory\":\"512\"}},\"privileged\":false,\"ports\":[]}]}},\"source\":\"userdefined\",\"name_prex\":\"aaa\",\"tags\":[],\"description\":\"\"}",
  "task_failed_count": 2,
  "task_success_count": 0,
  "task_total_count": 2,
  "tasks": [
    {
      "created_at": 1667218324,
      "extension_info": [
        {
          "key": "deployment_id",
          "value": "9bdefd92-c724-41f4-b07a-4b1061e096d6"
        }
      ],
      "reason": "",
      "status": "Successful",
      "target_id": "72eb5df1-295b-41f6-baed-d1a56728b0e0",
      "task_id": "382cca3e-88e6-4a7c-bf23-b637a99761f9",
      "task_name": "aaa-c530d"
    },
    {
      "created_at": 1667218325,
      "extension_info": [
        {
          "key": "deployment_id",
          "value": "4b4c7b0c-7ee8-4a7e-b79e-9291b7fd365d"
        }
      ],
      "reason": "",
      "status": "Successful",
      "target_id": "b1c0e722-ee98-4ae3-9224-881224cb32c9",
      "task_id": "ac04605b-c286-4f23-97e0-fe08366c36f5",
      "task_name": "aaa-ce854"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
