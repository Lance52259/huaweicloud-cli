# ListJobs

查询作业列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --output_types
    optional    array    query    输出类型，类型不超过10个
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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
    "output_types": [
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  payload
    string    实际返回信息
  payload.list.[N].id
    integer    作业id
  payload.list.[N].processor_id
    integer    算子id
  payload.list.[N].processor_name
    string    算子名称
  payload.list.[N].output_type
    string    输出类型
  payload.list.[N].data_id
    string    数据id
  payload.list.[N].status
    string    作业状态
  payload.list.[N].create_at
    integer    创建时间，UTC标准时间毫秒时间戳
  payload.list.[N].update_at
    integer    更新时间，UTC标准时间毫秒时间戳
  payload.list.[N].start_at
    integer    开始运行时间，作业未开始运行不返回该字段，UTC标准时间毫秒时间戳
  payload.list.[N].end_at
    integer    运行结束时间，作业未结束不返回该字段，UTC标准时间毫秒时间戳
  payload.list.[N].msg_code
    integer    错误码，作业状态正常不返回该字段(1:内部异常,10003:镜像不存在,10005:pvc不存在,10009:算子不存在,10011:获取实例资源异常,106:创建容器配置失败,107:镜像拉取失败,108:无效镜像,109:容器启动异常,110:创建容器失败,111:未选择数据仓库,201:数据包不存在,202:资源不可用,203:数据包类型异常,204:数据包状态不符合要求,205:场景片段不存在或源文件不存在,206:数据来源与算子类型不匹配,99999:作业运行失败)
  payload.list.[N].msg_error
    string    错误原因，作业状态正常不返回该字段
  payload.list.[N].submitting_duration
    integer    提交时长，毫秒单位(作业创建到k8s开始运行的时长)
  payload.list.[N].running_duration
    integer    运行时长，作业未开始运行不返回该字段，毫秒单位(k8s运行时长)
  payload.list.[N].resource_spec
    string    资源规格
  payload.list.[N].project_id
    string    项目id
  payload.list.[N].data_source
    string    输入数据来源
  payload.list.[N].workspace_id
    string    工作空间id
  payload.page_info
    string    分页信息
  payload.page_info.offset
    integer    查询偏移量
  payload.page_info.limit
    integer    返回个数上限
  payload.page_info.total
    integer    资源总数
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
