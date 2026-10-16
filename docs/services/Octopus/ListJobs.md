# ListJobs

查询作业列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_id
    optional    string    query    数据ID
  --end_time
    optional    integer    query    最大更新时间，UTC标准时间毫秒时间戳
  --id
    optional    integer    query    作业ID
  --limit
    optional    integer    query    返回个数上限
  --offset
    optional    integer    query    查询偏移量
  --output_types.[N]
    optional    array<string>    query    输出类型，类型不超过10个
  --processor_name
    optional    string    query    算子名称
  --sort
    optional    string    query    排序方式
  --start_time
    optional    integer    query    最小创建时间，UTC标准时间毫秒时间戳
  --status
    optional    string    query    作业状态
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. 执行 `hcloud Octopus ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "data_id": "value",
    "end_time": 1,
    "id": 1,
    "limit": 1,
    "offset": 1,
    "output_types.[N]": [
      "value1"
    ],
    "processor_name": "value",
    "sort": "value",
    "start_time": 1,
    "status": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud Octopus ListJobs --cli-profile=profileName --cli-jsonInput=request.json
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
  payload.list
    array    作业列表
  payload.list.create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.list.data_id
    string    数据id
  payload.list.data_source
    string    输入数据来源
  payload.list.end_at
    integer    运行结束时间，作业未结束不返回该字段，UTC标准时间毫秒时间戳
  payload.list.id
    integer    作业id
  payload.list.msg_code
    integer    错误码，作业状态正常不返回该字段(1:内部异常,10003:镜像不存在,10005:pvc不存在,10009:算子不存在,10011:获取实例资源异常,106:创建容器配置失败,107:镜像拉取失败,108:无效镜像,109:容器启动异常,110:创建容器失败,111:未选择数据仓库,201:数据包不存在,202:资源不可用,203:数据包类型异常,204:数据包状态不符合要求,205:场景片段不存在或源文件不存在,206:数据来源与算子类型不匹配,99999:作业运行失败)
  payload.list.msg_error
    string    错误原因，作业状态正常不返回该字段
  payload.list.output_type
    string    输出类型
  payload.list.processor_id
    integer    算子id
  payload.list.processor_name
    string    算子名称
  payload.list.project_id
    string    项目id
  payload.list.resource_spec
    string    资源规格
  payload.list.running_duration
    integer    运行时长，作业未开始运行不返回该字段，毫秒单位(k8s运行时长)
  payload.list.start_at
    integer    开始运行时间，作业未开始运行不返回该字段，UTC标准时间毫秒时间戳
  payload.list.status
    string    作业状态
  payload.list.submitting_duration
    integer    提交时长，毫秒单位(作业创建到k8s开始运行的时长)
  payload.list.update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.list.workspace_id
    string    工作空间id
  payload.page_info
    string    分页信息
  payload.page_info.limit
    integer    返回个数上限
  payload.page_info.offset
    integer    查询偏移量
  payload.page_info.total
    integer    资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "list": [
      {
        "create_at": 0,
        "data_id": "string",
        "data_source": "DATA_PACKAGE(数据包)",
        "end_at": 0,
        "id": 0,
        "msg_code": 0,
        "msg_error": "string",
        "output_type": "DATA_MARK(数据标记)",
        "processor_id": 0,
        "processor_name": "string",
        "project_id": "string",
        "resource_spec": "string",
        "running_duration": 0,
        "start_at": 0,
        "status": "QUEUING(排队中)",
        "submitting_duration": 0,
        "update_at": 0,
        "workspace_id": "string"
      }
    ],
    "page_info": {
      "limit": 0,
      "offset": 0,
      "total": 0
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
