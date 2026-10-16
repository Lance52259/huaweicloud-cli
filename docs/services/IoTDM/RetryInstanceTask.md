# RetryInstanceTask

用户可以调用此接口对运行失败的实例任务进行重试。


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/tasks/{{task_id}}/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  --task_id
    required    string    path    任务Id
```

## 请求示例

```bash
hcloud IoTDM RetryInstanceTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务Id
  type
    string    **参数说明**：实例任务类型。
    **取值范围**：
    - CREATE：创建实例任务
    - MODIFY：实例规格变更任务
    - DELETE：实例删除任务
    - FREEZE：实例冻结任务
    - UNFREEZE：实例解冻任务
    - UPDATE_ACCESS_CONFIG：修改实例接入信息任务
    - UPDATE_ALLOW_LISTS： 修改实例接入白名单任务
    - OPEN_SNAT：启用实例SNAT配置任务
  status
    string    **参数说明**：任务状态。
    **取值范围**：
    - PENDING：等待执行
    - RUNNING：执行中
    - SUCCESS：执行成功
    - FAILED：执行失败
  status_detail
    string    **参数说明**：任务状态描述。
  create_time
    string    **参数说明**：实例任务的创建时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  start_time
    string    **参数说明**：实例任务的开始时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  end_time
    string    **参数说明**：实例任务的结束时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  target_config.flavor.type
    string    **参数说明**：待创建设备接入实例的规格名称。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)中的规格编码。
  target_config.flavor.size
    integer    **参数说明**：待创建设备接入标准版实例的单元数量。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。当instance_type是standard时，该参数必填。
  target_config.charge_mode
    string    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  operate_window.start_time
    string    **参数说明**：变更时间窗开始时间，UTC时间，格式为："HH:mm"
  operate_window.end_time
    string    **参数说明**：变更时间窗结束时间，UTC时间，格式为："HH:mm"
  progress
    integer    **参数说明**：任务进度"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2021-08-19T01:52:49.493Z",
  "end_time": "2021-08-19T01:52:49.492Z",
  "operate_window": {
    "end_time": "22:00",
    "start_time": "18:00"
  },
  "progress": 80,
  "start_time": "2021-08-19T01:52:49.492Z",
  "status": "RUNNING",
  "target_config": {
    "flavor": {
      "size": 2,
      "type": "iotda.standard.s2"
    }
  },
  "task_id": "075f413d-a3bb-4243-974d-8eb9221c1234",
  "type": "MODIFY"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
