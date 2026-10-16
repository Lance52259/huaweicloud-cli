# ShowJob

查询Job的执行状态。

对于创建云应用服务器命令下发后会返回job_id，通过job_id可以查询任务的执行状态。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/job/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.job_id
    string    任务ID。
  job.job_type
    integer    job类型，固定值1。
  job.job_status
    integer    job执行状态
    - 0：失败。（如果是开通失败，云运营查询到失败状态，直接退费给客户。如果是变更失败，当前是发运维工单，暂时还不是直接退费给客户。）
    - 1：成功。（处理结果成功。）
    - 2：处理中。
    - 3：正在初始化。
  job.sub_jobs.[N].job_id
    string    子job标识。
  job.sub_jobs.[N].job_type
    integer    任务类型，固定值2：子Job。
  job.sub_jobs.[N].job_status
    integer    job状态
    - 0：失败。
    - 1：成功。
    - 2：处理中。
    - 3：正在初始化。
  job.sub_jobs.[N].entities.[N].resource_id
    string    客户在云服务Console上可见的资源实例Id，全局唯一，且不可更改，最大64个字符。
     注：“规格变更”场景下（包括升降配），是对某个资源实例的规格进行调整，
     该资源实例其他信息（比如资源Id、资源名称）和运行的业务数据不变化。
  job.sub_jobs.[N].entities.[N].resource_name
    string    资源名称；创建、有最新资源名称场景，必填。
  job.sub_jobs.[N].entities.[N].cloud_service_type
    string    云服务类型编码；新购、规格变更场景，必填：
    - hws.service.type.vdi
    - hws.service.type.marketplace
  job.sub_jobs.[N].entities.[N].resource_type
    string    资源类型编码；新购、规格变更场景，必填:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  job.sub_jobs.[N].entities.[N].resource_spec_code
    string    资源规格编码；新购、规格变更场景，必填。
  job.sub_jobs.[N].entities.[N].spec_type.{*}
    object    规格类型，运营上需要呈现和使用的一些规格属性，多个使用K:V格式。
    比如带宽的共享/独享(shareable:true/false)，数据盘的系统盘/数据盘类型(root:true/false)。
    当前针对共享带宽、共享盘使用，必填。
  job.sub_jobs.[N].entities.[N].spec_size
    number    某些规格属性大小：比如带宽大小、数据盘大小。
  job.sub_jobs.[N].entities.[N].measure
    integer    specSize的单位编码，比如GB、M，有specSize时，此字段必填。
  job.sub_jobs.[N].entities.[N].processed_time
    string    处理时间。
  job.sub_jobs.[N].entities.[N].is_main_resource
    integer    该resourceId是否是主资源（仅开通场景使用，其他场景为空）。
    * `1` - 是
    * `0` - 否
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_id
    string    关联的资源ID。
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_name
    string    有资源名称的云资源，都需要返回resourceName，如果为空值，则返回“”。
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_type
    integer    * 关联关系类型，描述relativeResourceId和resourceId间的关联关系：
       * 0：挂载(弱关联)，表示relativeResourceId和resourceId两者有关联关系，
        * 但是两者可以独立使用、分别进行交易，且分别使用和交易都不影响整套云服务的使用；比如云主机和数据盘。 *
        1：绑定(强关联)，表示relativeResourceId和resourceId是强绑定关系，
         两者必须一起使用、一起进行交易，缺少其中一个会造成整套云服务不能使用；比如云主机和系统盘。
              缺省值为0(挂载)。
              subResources中的RelativeResource，此字段是必填；mainResources中的RelativeResource。
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_cloud_service_type
    string    依赖云服务类型：
    - hws.service.type.ec2
  job.sub_jobs.[N].entities.[N].main_resources.[N].relative_resource_type
    string    依赖资源类型：
    - hws.resource.type.vm
  job.sub_jobs.[N].entities.[N].main_resources.[N].extend_params
    string    扩展信息，Key:Value格式。
  job.sub_jobs.[N].entities.[N].extend_params
    string    expireTime：到期时间，域名注册服务使用。
     UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ（2016-06-28T00:00:00Z）。
  job.sub_jobs.[N].entities.[N].old_resource_id
    string    仅针对ECS/BMS云服务的“切换操作系统”场景使用。
    云主机切换操作系统的资源id会变化场景。
    填写变更前老的资源Id。资源Id未变化，无此字段。
  job.sub_jobs.[N].entities.[N].old_cloud_service_type
    string    仅针对ECS/BMS云服务的“切换操作系统”场景使用：云主机切换操作系统的云服务类型编码会变化场景。
    填写变更前老的云服务类型编码。云服务类型未变化，无此字段。
  job.sub_jobs.[N].entities.[N].old_resource_type
    string    仅针对ECS/BMS云服务“切换操作系统”场景使用。
    云主机切换操作系统的资源类型编码会变化场景。
    填写变更前老的资源类型编码。资源类型未变化，无此字段。
  job.sub_jobs.[N].begin_time
    string    任务开始时间。
  job.sub_jobs.[N].end_time
    string    任务结束时间。
  job.sub_jobs.[N].expected_end_time
    string    云服务预估的Job处理结束时间，只针对job有效，针对子job无效。
  job.sub_jobs.[N].execute_code
    string    Job执行结果码。
  job.sub_jobs.[N].execute_message
    string    Job执行结果描述，以及每个SubJob的执行结果描述。
  job.begin_time
    string    Job处理开始时间。
  job.end_time
    string    job处理结束时间。
  job.expected_end_time
    string    云服务预估的Job处理结束时间，只针对job有效，针对子job无效。
  job.execute_code
    string    Job执行结果码。
  job.execute_message
    string    Job执行结果描述，以及每个SubJob的执行结果描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "begin_time": "2023-06-06T02:30:06Z",
    "end_time": "2023-06-06T02:45:49Z",
    "execute_code": "",
    "execute_message": "",
    "expected_end_time": "2023-06-06T15:55:57Z",
    "job_id": "575768277444198400",
    "job_status": 0,
    "job_type": 1,
    "sub_jobs": [
      {
        "begin_time": "2023-06-06T02:30:06Z",
        "end_time": "2023-06-06T02:45:49Z",
        "entities": [],
        "job_id": "575768277481947136",
        "job_status": 0,
        "job_type": 2
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
