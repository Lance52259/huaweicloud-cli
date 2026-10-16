# ListPlaybookVersions

查询剧本版本列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    剧本ID
  --workspace_id
    required    string    path    工作空间ID
  --enabled
    optional    integer    query    启用/禁用
  --limit
    optional    integer    query    分页查询参数，用于指定一次查询最多的结果数，从1开始
  --offset
    optional    integer    query    分页查询参数。用于指定查询结果的起始位置，从0开始
  --status
    optional    string    query    剧本版本状态，编辑中：EDITING 审核中：APPROVING 不通过：UNPASSED 已发布：PUBLISHED
  --version_type
    optional    integer    query    版本类型， 草稿版本：0 正式版本：1
```

## 请求示例

1. 执行 `hcloud SecMaster ListPlaybookVersions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPlaybookVersions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "enabled": 1,
    "limit": 1,
    "offset": 1,
    "status": "value",
    "version_type": 1
  }
}
```

```bash
hcloud SecMaster ListPlaybookVersions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  total
    integer    总数
  data.[N].id
    string    剧本版本ID
  data.[N].description
    string    描述
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
  data.[N].project_id
    string    项目ID
  data.[N].creator_id
    string    创建者ID
  data.[N].modifier_id
    string    修改者ID
  data.[N].playbook_id
    string    剧本ID
  data.[N].version
    string    版本号
  data.[N].enabled
    boolean    是否激活
  data.[N].status
    string    状态. (EDITING--编辑中, APPROVING--审核中, UNPASSED--审核不通过, PUBLISHED--审核通过)
  data.[N].action_strategy
    string    执行策略. 目前仅支持异步并发执行，对应值为ASYNC
  data.[N].rule_enable
    boolean    过滤规则是否启用
  data.[N].dataclass_id
    string    数据类ID
  data.[N].trigger_type
    string    触发方式. EVENT--事件触发, TIMER--定时触发
  data.[N].dataobject_create
    boolean    标识数据对象是否创建时触发剧本
  data.[N].dataobject_update
    boolean    标识数据对象是否更新时触发剧本
  data.[N].dataobject_delete
    boolean    标识数据对象是否删除时触发剧本
  data.[N].version_type
    integer    **参数解释：**
    版本类型
    - 0 草稿版本
    - 1 正式版本
    
    **约束限制：**
    不涉及
    **取值范围：**
    - 0
    - 1
    
    **默认取值：**
    0
  data.[N].rule_id
    string    过滤规则ID
  data.[N].dataclass_name
    string    数据类名称
  data.[N].approve_name
    string    审核者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": [
    {
      "action_strategy": "sync",
      "approve_name": "string",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "dataclass_name": "string",
      "dataobject_create": true,
      "dataobject_delete": true,
      "dataobject_update": true,
      "description": "This is a description.",
      "enabled": true,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "rule_enable": true,
      "rule_id": "string",
      "status": "editing",
      "trigger_type": "event",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "version": "v1.1.1",
      "version_type": 1
    }
  ],
  "message": "success",
  "page": 10,
  "size": 3,
  "total": 41
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
