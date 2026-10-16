# ShowGaussMySqlJobInfo

获取TaurusDB任务中心指定ID的任务信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --id
    required    string    query    任务ID。
```

## 请求示例

```bash
hcloud GaussDB ShowGaussMySqlJobInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.id
    string    任务ID。
  job.name
    string    任务名称。
  job.status
    string    任务执行状态。
    
    取值：
    - 值为“Pending”，表示延时任务，未执行。
    - 值为“Running”，表示任务正在执行。
    - 值为“Completed”，表示任务执行成功。
    - 值为“Failed”，表示任务执行失败。
  job.created
    string    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  job.ended
    string    结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  job.process
    string    任务执行进度。执行中状态才返回执行进度，例如60%，否则返回""。
  job.instance.id
    string    实例ID。
  job.instance.name
    string    实例名称。
  job.entities
    object    根据不同的任务，显示不同的内容。
  job.fail_reason
    string    任务执行失败时的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "created": "2018-08-06T10:41:14+0800",
    "ended": "2018-08-06T16:41:14+0000",
    "entities": {
      "instance": {
        "datastore": {
          "type": "gaussdb-mysql",
          "version": "8.0"
        },
        "endpoint": "192.168.1.203:3306",
        "type": "Cluster"
      },
      "resource_ids": [
        "a48e43ff268f4c0e879652d65e63d0fbin07.vm",
        "a48e43ff268f4c0e879652d65e63d0fbin07.volume"
      ]
    },
    "id": "31b8ae23-c687-4d80-b7b4-42a66c9bb886",
    "instance": {
      "id": "a48e43ff268f4c0e879652d65e63d0fbin07",
      "name": "DO-NOT-TOUCH-mgr2-mysql-single"
    },
    "name": "CreateGaussDBforMySQLInstance",
    "process": "",
    "status": "Completed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
