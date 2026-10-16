# CheckScheduleTaskExist

查询目标实例在任务中心是否有相同的类型的定时任务。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/schedule-tasks/exist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --schedule_type
    required    string    body    **参数解释**：
    定时任务类型。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
      - PROXY_VERSION_UPGRADE：表示升级数据库代理的内核小版本。
      - VERSION_UPGRADE：表示升级实例的内核小版本。
      - RESIZE_FLAVOR：表示实例规格变更。
      - REBOOT_NODE：表示重启节点。
      - REBOOT_INSTANCE：表示重启实例。
    
    **默认取值**：
      不涉及。
  --proxy_id
    optional    string    body    **参数解释**：
    数据库代理ID。
    获取方法请参见[查询数据库代理信息列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlProxyList.html)。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB CheckScheduleTaskExist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckScheduleTaskExist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "proxy_id": "value",
    "schedule_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CheckScheduleTaskExist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exist
    boolean    **参数解释**：
    
    定时任务类型是否存在。
    **取值范围**：
    - true：指定的定时任务类型已存在。
    - false：指定的定时任务类型不存在。
  scheduled_tasks.[N].create_time
    integer    **参数解释**：
    
    任务创建时间。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].datastore_type
    string    **参数解释**：
    
    数据库类型。
    
    **取值范围**：
    目前只支持gaussdb-mysql。
  scheduled_tasks.[N].end_time
    integer    **参数解释**：
    
    任务结束时间。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].instance_id
    string    **参数解释**：
    
    任务绑定的实例ID。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].instance_name
    string    **参数解释**：
    
    任务绑定的实例名称。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].instance_status
    string    **参数解释**：
    
    任务绑定的实例状态。
    
    **取值范围**：
    - NORMAL：实例正常状态。
    - BACKING_UP：实例备份中状态。
    - MODIFYING：实例修改中状态。
    - REBUILDING：实例重建中状态。
    - RESTORING：实例恢复中状态。
    - FROZEN：实例已冻结状态。
    - FAILED：实例状态异常。
    - DELETING：实例删除中状态。
    - CREATE_FAILED：实例创建失败状态。
  scheduled_tasks.[N].project_id
    string    **参数解释**：
    
    租户项目ID。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].proxy_id
    string    **参数解释**：
    
    任务使用的数据库代理ID。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].proxy_name
    string    **参数解释**：
    
    任务使用的数据库代理名称。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].start_time
    integer    **参数解释**：
    
    任务开始时间。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].target_config.{*}
    string    **参数解释**：
    
    任务的目标端配置信息，以键值对形式存储。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].task_id
    string    **参数解释**：
    
    任务ID，此参数是任务的唯一标识。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].task_name
    string    **参数解释**：
    
    任务名称。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].task_order
    integer    **参数解释**：
    
    任务执行顺序。
    
    **取值范围**：
    不涉及。
  scheduled_tasks.[N].task_status
    string    **参数解释**：
    
    任务状态。
    
    **取值范围**：
    - RUNNING：任务正在执行。
    - SUCCESS：任务执行成功。
    - FAIL：任务执行失败。
    - CANCELED：任务被取消。
    - WAITING：任务等待执行。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exist": true,
  "scheduled_tasks": [
    {
      "create_time": 0,
      "datastore_type": "string",
      "end_time": 0,
      "instance_id": "string",
      "instance_name": "string",
      "instance_status": "string",
      "project_id": "string",
      "proxy_id": "string",
      "proxy_name": "string",
      "start_time": 0,
      "target_config": {
        "{*}": "string"
      },
      "task_id": "string",
      "task_name": "string",
      "task_order": 0,
      "task_status": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
