# ModifyHarvestTask

修改Live2VOD任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/ott/harvest/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --job_id
    required    string    body    任务Id。必选配置
  --app_name
    optional    string    body    组名或应用名
  --domain
    optional    string    body    频道推流域名
  --end_time
    optional    integer    body    结束时间。Unix时间戳，单位为秒
  --event_name
    optional    string    body    事件名称。必选配置
  --id
    optional    string    body    频道ID。频道唯一标识，为必填项。
  --package_info.packaging_group_id
    optional    string    body    VOD 打包信息，转封装模板ID，模板ID通过VOD查询
  --package_info.resource_id
    optional    string    body    DRM resourceID
  --start_time
    optional    integer    body    开始时间。Unix时间戳，单位为秒
  --task_desc
    optional    string    body    任务描述，可选配置
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ModifyHarvestTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyHarvestTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "end_time": 1716610000,
    "event_name": "xxxx event",
    "id": "channelId",
    "job_id": "job_id",
    "package_info": {
      "packaging_group_id": "vod_group_id",
      "resource_id": "resource_id"
    },
    "start_time": 0,
    "task_desc": "任务描述"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ModifyHarvestTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID
  domain
    string    频道推流域名
  app_name
    string    组名或应用名
  id
    string    频道ID。频道唯一标识，为必填项。
  start_time
    integer    开始时间。Unix时间错，单位为秒
  end_time
    integer    结束时间。Unix时间错，单位为秒
  create_time
    integer    任务创建时间。Unix时间错，单位为秒
  event_name
    string    事件名称
  task_desc
    string    任务描述
  status
    string    任务状态，取值为 [ UNSTART、IN_PROGRESS、SUCCEEDED、FAILED ]
  max_retry_cnt
    integer    任务状态为FAILED时，最大允许重试的次数
  package_info.packaging_group_id
    string    VOD 打包信息，转封装模板ID，模板ID通过VOD查询
  package_info.resource_id
    string    DRM resourceID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_name": "ott",
  "create_time": 1716608646,
  "domain": "push.testott.hls.com",
  "end_time": 32535086450,
  "event_name": "event_name xxx",
  "id": "test",
  "job_id": "domain_appName_id_startTime_endTime",
  "max_retry_cnt": 0,
  "package_info": {
    "packageing_group_id": null,
    "resource_id": null
  },
  "start_time": 32535086400,
  "status": "UNSTART",
  "task_desc": "task_desc xxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "the harvest job is not exist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
