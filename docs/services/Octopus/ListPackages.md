# ListPackages

获取数据包列表

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/data/packages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_recycle
    required    boolean    query    是否已回收
  --calibration_id
    optional    integer    query    标定id
  --collect_end_at
    optional    integer    query    最大收集时间，UTC标准时间毫秒时间戳
  --collect_start_at
    optional    integer    query    最小收集时间，UTC标准时间毫秒时间戳
  --data_source
    optional    string    query    传输方式
  --dcl_id
    optional    string    query    导入id或数据递送单号，DCL或DO开头，加13位数字
  --end_at
    optional    integer    query    最大导入时间，UTC标准时间毫秒时间戳
  --has_opendata
    optional    boolean    query    是否是opendata数据包
  --id
    optional    string    query    模糊查询：数据包ID
  --ids
    optional    array    query    批量查询：数据包ID
  --limit
    optional    integer    query    返回个数上限
  --mode
    optional    string    query    驾驶模式
  --module
    optional    string    query    模块
  --name
    optional    string    query    模糊查询：数据包名称
  --offset
    optional    integer    query    查询偏移量
  --project
    optional    string    query    项目
  --sort
    optional    string    query    排序方式
  --start_at
    optional    integer    query    最小导入时间，UTC标准时间毫秒时间戳
  --station
    optional    string    query    采集站点
  --status
    optional    string    query    数据包状态，配合is_recycle字段使用。
    is_recycle=true时，状态有NOT_RECYCLED，RECYCLED，DELETING，FAILED，DELETED。
    is_recycle=false时，状态有CREATED，SCANNING，NORMAL，ABNORMAL，PRE_DESENSITIZATION，IN_DESENSITIZATION，DESENSITIZATION_SUCCESS，DESENSITIZATION_FAILED
  --tags
    optional    array    query    标签筛选，最大长度10
  --vehicle_name
    optional    string    query    车辆名称
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus ListPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListPackages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "calibration_id": 1,
    "collect_end_at": 1,
    "collect_start_at": 1,
    "data_source": "value",
    "dcl_id": "value",
    "end_at": 1,
    "has_opendata": true,
    "id": "value",
    "ids": [
      "value1"
    ],
    "is_recycle": true,
    "limit": 1,
    "mode": "value",
    "module": "value",
    "name": "value",
    "offset": 1,
    "project": "value",
    "sort": "value",
    "start_at": 1,
    "station": "value",
    "status": "value",
    "tags": [
      "value1"
    ],
    "vehicle_name": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus ListPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  payload
    string    实际返回信息
  payload.list.[N].id
    string    数据包id
  payload.list.[N].user_id
    string    用户id
  payload.list.[N].project_id
    string    项目id
  payload.list.[N].dcl_id
    string    导入任务id
  payload.list.[N].status
    string    数据包状态
  payload.list.[N].name
    string    数据包名称
  payload.list.[N].data_type
    string    数据包类型
  payload.list.[N].vehicle_id
    integer    车辆id
  payload.list.[N].vehicle_name
    string    车辆名
  payload.list.[N].calibration_id
    integer    标定id(数据包yaml没有写此项 ，则不返回此项)
  payload.list.[N].storage_size
    integer    数据包大小
  payload.list.[N].recycled_time
    integer    放入回收站时间，UTC标准时间毫秒时间戳(数据包没有放入回收站 ，则不返回此项)
  payload.list.[N].create_at
    integer    数据包创建时间，UTC标准时间毫秒时间戳
  payload.list.[N].update_at
    integer    数据包更新时间，UTC标准时间毫秒时间戳
  payload.list.[N].can_replay
    boolean    是否能够回放
  payload.list.[N].data_source
    string    传输方式
  payload.list.[N].topic_types.[N]
    array<string>    传感器类型
  payload.list.[N].replay_job_status
    integer    回放作业状态
  payload.list.[N].processor_job_ids.[N]
    array<integer>    数据包处理作业id
  payload.list.[N].processor_ids.[N]
    array<integer>    数据包处理算子id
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
  meta_info
    string    元数据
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
  "payload": {
    "list": [
      {
        "calibration_id": 0,
        "can_replay": true,
        "create_at": 0,
        "data_source": "OBS(对象存储)",
        "data_type": "ROSBAG",
        "dcl_id": "string",
        "id": "string",
        "name": "string",
        "processor_ids": [
          0
        ],
        "processor_job_ids": [
          0
        ],
        "project_id": "string",
        "recycled_time": 0,
        "replay_job_status": "1(未解析)",
        "status": "CREATED(已创建)",
        "storage_size": 0,
        "topic_types": [
          "string"
        ],
        "update_at": 0,
        "user_id": "string",
        "vehicle_id": 0,
        "vehicle_name": "string",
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
