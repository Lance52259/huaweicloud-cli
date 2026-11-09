# CreateJob

创建作业

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_id
    required    string    body    输入数据id。取值为数据仓库id时表示以数据仓库数据作为作业输入，可以使用warehouse_filters字段对输入数据进行筛选
  --data_source
    required    string    body    输入数据来源
  --processor_id
    required    integer    body    算子id
  --resource_spec
    required    string    body    资源规格，示例：1Core_4GiB。具体获取方式可参考“查询可用资源规格“接口
  --workspace_id
    required    string    body    工作空间id
  --envs.[N].key
    optional    string    body    环境变量键，不能重复，配置环境变量时此项必填
  --envs.[N].value
    optional    string    body    环境变量值，配置环境变量时此项必填
  --priority
    optional    integer    body    作业优先级，数值越大优先级越高
  --warehouse_filters
    optional    string    body    当data_id字段的取值为数据仓库id时，本结构体配置数据仓库输入数据筛选条件
  --warehouse_filters.and_custom_attributes.[N]
    optional    array<string>    body    按自定义属性筛选，多个属性取交集，attribute最多5个
  --warehouse_filters.and_tags.[N]
    optional    array<integer>    body    按标签筛选，多个标签取交集，tag最多5个
  --warehouse_filters.data_process_task_ids.[N]
    optional    array<string>    body    数据处理任务id列表，id最多5个
  --warehouse_filters.end_time
    optional    integer    body    创建时间最大值时间，UTC标准时间毫秒时间戳
  --warehouse_filters.file_name
    optional    string    body    文件名称筛选
  --warehouse_filters.file_types.[N]
    optional    array<string>    body    文件类型列表，file_type最多10个
  --warehouse_filters.or_custom_attributes.[N]
    optional    array<string>    body    按自定义属性筛选，多个属性取并集，attribute最多5个
  --warehouse_filters.or_tags.[N]
    optional    array<integer>    body    按标签筛选，多个标签取并集，tag最多5个
  --warehouse_filters.raw_data_ids.[N]
    optional    array<string>    body    原始数据id列表，id最多5个
  --warehouse_filters.start_time
    optional    integer    body    创建时间最小值时间，UTC标准时间毫秒时间戳
  --warehouse_id
    optional    string    body    输出到数据仓库的id。当算子类型为数据标记、数据集、数据图表和回放仿真时必填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_id": "string",
    "data_source": "DATA_PACKAGE(数据包)",
    "envs": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "priority": 0,
    "processor_id": 0,
    "resource_spec": "string",
    "warehouse_filters": {
      "and_custom_attributes": [
        {}
      ],
      "and_tags": [
        {}
      ],
      "data_process_task_ids": [
        {}
      ],
      "end_time": 0,
      "file_name": "string",
      "file_types": [
        {}
      ],
      "or_custom_attributes": [
        {}
      ],
      "or_tags": [
        {}
      ],
      "raw_data_ids": [
        {}
      ],
      "start_time": 0
    },
    "warehouse_id": "string",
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
hcloud Octopus CreateJob --cli-profile=profileName --cli-jsonInput=request.json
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
