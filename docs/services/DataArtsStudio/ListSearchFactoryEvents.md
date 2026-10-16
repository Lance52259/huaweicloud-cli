# ListSearchFactoryEvents

查询事件列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/event`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --workspace_id
    required    string    query    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --end_time
    optional    integer    query    创建时间检索区间，终止时间戳，单位毫秒。默认为当天23点59分59秒，当start_time有值时，该值不能为空，最大查询范围为180天。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。范围[1,100]
    默认值：10
  --name
    optional    string    query    基线任务名称。
  --offset
    optional    integer    query    分页列表的页数，默认值为1。取值范围大于等于1。
  --order_by
    optional    string    query    排序规则，示例 happen_time_ms asc asc，表示按照优先级升序排序，有如下取值：
    - happen_time_ms asc asc: 按照触发事件升序。
    - happen_time_ms asc desc: 按照触发事件降序。
     默认不排序。
  --owner_name
    optional    string    query    责任人名称。
  --start_time
    optional    integer    query    创建时间检索区间，起始时间戳，单位毫秒。默认为当天0点0分0秒，当end_time有值时，该值不能为空。
  --status
    optional    string    query    事件状态:
    - NEW_DISCOVERY: 新发现
    - PROCESSING: 处理中
    - RESTORED: 已恢复
    - IGNORED: 已忽略
  --task_name
    optional    string    query    作业名称
  --type
    optional    string    query    事件类型: 
    - ERROR: 出错
    - SLOW_DOWN: 变慢
    
    默认查询全部事件类型。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSearchFactoryEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSearchFactoryEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "start_time": 1,
    "status": "value",
    "task_name": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSearchFactoryEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].id
    string    事件ID。
  events.[N].name
    string    事件名称。
  events.[N].type
    string    事件类型，取值为ERROR和SLOW_DOWN。
  events.[N].status
    string    事件状态，取值为NEW_DISCOVERY、PROCESSING、RESTORED和IGNORED。
  events.[N].baseline_name
    string    基线任务名称。
  events.[N].task_name
    string    作业名称。
  events.[N].task_id
    string    作业ID。
  events.[N].task_version
    integer    作业版本号。
  events.[N].happen_time
    integer    发生时间戳，单位毫秒。
  events.[N].owner_name
    string    责任人用户名称。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "baseline_name": "4031_shell",
      "happen_time": 1766010392378,
      "id": "1088289210953121954",
      "name": "4031_shell#Thu Dec 18 06:26:32 CST 2025#ERROR",
      "owner_name": "zhuangzhaodian",
      "status": "NEW_DISCOVERY",
      "task_id": "935334",
      "task_name": "job_4031_shell",
      "task_version": 3,
      "type": "ERROR"
    },
    {
      "baseline_name": "4541_shell",
      "happen_time": 1765985208900,
      "id": "2147524399834547463",
      "name": "4541_shell#Wed Dec 17 23:26:48 CST 2025#ERROR",
      "owner_name": "zhuangzhaodian",
      "status": "NEW_DISCOVERY",
      "task_id": "935332",
      "task_name": "job_0047111_shell",
      "task_version": 14,
      "type": "ERROR"
    }
  ],
  "total": 38
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
