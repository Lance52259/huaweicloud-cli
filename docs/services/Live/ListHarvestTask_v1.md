# ListHarvestTask

查询Live2VOD任务，支持批量查询。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ott/harvest/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --app_name
    optional    string    query    组名或应用名
  --domain
    optional    string    query    推流域名
  --end_time
    optional    integer    query    结束，Unix时间戳：单位是秒
  --event_name
    optional    string    query    事件名称
  --id
    optional    string    query    频道ID
  --job_id
    optional    string    query    任务ID
  --limit
    optional    integer    query    每页记录数，取值范围[1,100]，默认值10
  --offset
    optional    integer    query    偏移量。表示从此偏移量开始查询，offset大于等于0
  --start_time
    optional    integer    query    开始时间，Unix时间戳：单位是秒
```

## 请求示例

1. 执行 `hcloud Live ListHarvestTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListHarvestTask/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "end_time": 1,
    "event_name": "value",
    "id": "value",
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

```bash
hcloud Live ListHarvestTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总任务数
  harvest_tasks.[N].job_id
    string    任务ID
  harvest_tasks.[N].domain
    string    频道推流域名
  harvest_tasks.[N].app_name
    string    组名或应用名
  harvest_tasks.[N].id
    string    频道ID。频道唯一标识，为必填项。
  harvest_tasks.[N].start_time
    integer    开始时间。Unix时间错，单位为秒
  harvest_tasks.[N].end_time
    integer    结束时间。Unix时间错，单位为秒
  harvest_tasks.[N].create_time
    integer    任务创建时间。Unix时间错，单位为秒
  harvest_tasks.[N].event_name
    string    事件名称
  harvest_tasks.[N].task_desc
    string    任务描述
  harvest_tasks.[N].status
    string    任务状态，取值为 [ UNSTART、IN_PROGRESS、SUCCEEDED、FAILED ]
  harvest_tasks.[N].max_retry_cnt
    integer    任务状态为FAILED时，最大允许重试的次数
  harvest_tasks.[N].package_info.packaging_group_id
    string    VOD 打包信息，转封装模板ID，模板ID通过VOD查询
  harvest_tasks.[N].package_info.resource_id
    string    DRM resourceID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "harvest_tasks": [
    {
      "app_name": "ott",
      "create_time": 1716608646,
      "domain": "push.testott.hls.com",
      "end_time": 1716608846,
      "event_name": "event_name xxx",
      "id": "test",
      "job_id": "domain_appName_id_startTime_endTime",
      "package_info": {
        "packageing_group_id": null,
        "resource_id": null
      },
      "start_time": 1716608446,
      "task_desc": "task_desc xxx"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
