# QueryJobDetail

查询作业详情

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/jobs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    作业id
```

## 请求示例

```bash
hcloud Octopus QueryJobDetail --cli-profile=profileName --project_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info
    string    -
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.item
    string    作业详情
  payload.item.create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.item.data_id
    string    输入数据id
  payload.item.end_at
    integer    运行结束时间，作业未结束不返回该字段，UTC标准时间毫秒时间戳
  payload.item.envs
    array    环境变量
  payload.item.envs.key
    string    环境变量键，不能重复，配置环境变量时此项必填
  payload.item.envs.value
    string    环境变量值，配置环境变量时此项必填
  payload.item.id
    integer    作业id
  payload.item.msg_code
    integer    错误码，作业状态正常不返回该字段(1:内部异常,10003:镜像不存在,10005:pvc不存在,10009:算子不存在,10011:获取实例资源异常,106:创建容器配置失败,107:镜像拉取失败,108:无效镜像,109:容器启动异常,110:创建容器失败,111:未选择数据仓库,201:数据包不存在,202:资源不可用,203:数据包类型异常,204:数据包状态不符合要求,205:场景片段不存在或源文件不存在,206:数据来源与算子类型不匹配,99999:作业运行失败)
  payload.item.msg_error
    string    错误原因，作业状态正常不返回该字段
  payload.item.output_type
    string    输出类型
  payload.item.processor_id
    integer    算子id
  payload.item.processor_name
    string    算子名称
  payload.item.project_id
    string    项目id
  payload.item.resource_spec
    string    资源规格
  payload.item.start_at
    integer    运行开始时间，作业未开始运行不返回该字段，UTC标准时间毫秒时间戳
  payload.item.status
    string    作业状态
  payload.item.update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.item.user_id
    string    用户id
  payload.item.warehouse_filters
    string    数据仓库筛选参数
  payload.item.warehouse_filters.and_custom_attributes
    array    按自定义属性筛选，多个属性取交集，attribute最多5个
  payload.item.warehouse_filters.and_tags
    array    按标签筛选，多个标签取交集，tag最多5个
  payload.item.warehouse_filters.data_process_task_ids
    array    数据处理任务id列表，id最多5个
  payload.item.warehouse_filters.end_time
    integer    创建时间最大值时间，UTC标准时间毫秒时间戳
  payload.item.warehouse_filters.file_name
    string    文件名称筛选
  payload.item.warehouse_filters.file_types
    array    文件类型列表，file_type最多10个
  payload.item.warehouse_filters.or_custom_attributes
    array    按自定义属性筛选，多个属性取并集，attribute最多5个
  payload.item.warehouse_filters.or_tags
    array    按标签筛选，多个标签取并集，tag最多5个
  payload.item.warehouse_filters.raw_data_ids
    array    原始数据id列表，id最多5个
  payload.item.warehouse_filters.start_time
    integer    创建时间最小值时间，UTC标准时间毫秒时间戳
  payload.item.warehouse_id
    string    输出到数据仓库的ID
  payload.item.workspace_id
    string    工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": {
      "create_at": 0,
      "data_id": "string",
      "end_at": 0,
      "envs": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "id": 0,
      "msg_code": 0,
      "msg_error": "string",
      "output_type": "DATA_MARK(数据标记)",
      "processor_id": 0,
      "processor_name": "string",
      "project_id": "string",
      "resource_spec": "string",
      "start_at": 0,
      "status": "QUEUING(排队中)",
      "update_at": 0,
      "user_id": "string",
      "warehouse_filters": {
        "and_custom_attributes": [
          "string"
        ],
        "and_tags": [
          0
        ],
        "data_process_task_ids": [
          "string"
        ],
        "end_time": 0,
        "file_name": "string",
        "file_types": [
          "IMAGE(图片)"
        ],
        "or_custom_attributes": [
          "string"
        ],
        "or_tags": [
          0
        ],
        "raw_data_ids": [
          "string"
        ],
        "start_time": 0
      },
      "warehouse_id": "string",
      "workspace_id": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
