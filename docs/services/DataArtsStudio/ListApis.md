# ListApis

查询API列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --x-return-publish-messages
    optional    string    header    是否返回专享版API的发布信息。
  --api_type
    optional    string    query    API类型。
  --create_user
    optional    string    query    根据API创建用户模糊查询。
  --description
    optional    string    query    根据API描述信息模糊查询。
  --end_time
    optional    string    query    根据API创建时间过滤，结束时间，如2024-04-05T15:59:59.998Z。
  --limit
    optional    integer    query    查询条数, 即查询Y条数据。
  --name
    optional    string    query    根据API名称模糊查询。
  --offset
    optional    integer    query    查询起始坐标, 即跳过前X条数据。仅支持0或limit的整数倍，不满足则向下取整。
  --publish_status
    optional    string    query    API发布状态。
  --start_time
    optional    string    query    根据API创建时间过滤，开始时间，如2024-02-24T16:00:00.000Z。
  --table_name
    optional    string    query    根据API用到的数据库表名模糊查询。
  --tags
    optional    array<string>    query    标签。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListApis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListApis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "api_type": "value",
    "create_user": "value",
    "description": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "publish_status": "value",
    "start_time": "value",
    "table_name": "value",
    "tags": [
      "value1"
    ]
  }
}
```

```bash
hcloud DataArtsStudio ListApis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    API总数量
  records.[N].id
    string    API ID
  records.[N].name
    string    API名称
  records.[N].group_id
    string    API分组ID（共享版）
  records.[N].description
    string    API描述
  records.[N].status
    string    API状态（共享版）
  records.[N].debug_status
    string    API调试状态（共享版）
  records.[N].publish_messages.[N].id
    string    发布编号
  records.[N].publish_messages.[N].api_id
    string    api编号
  records.[N].publish_messages.[N].instance_id
    string    集群编号
  records.[N].publish_messages.[N].instance_name
    string    集群名称
  records.[N].publish_messages.[N].api_status
    string    api状态
  records.[N].publish_messages.[N].api_debug
    string    api调试状态
  records.[N].type
    string    API 类型
  records.[N].manager
    string    API审核人
  records.[N].create_user
    string    API创建者
  records.[N].create_time
    integer    API 创建时间
  records.[N].authorization_status
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "create_time": 1579162215000,
      "debug_status": "API_DEBUG_WAITING",
      "description": "api description",
      "id": "fd0beac79418d65e3b3ed24a6e53b24b",
      "manager": "admin",
      "name": "testApi",
      "status": "API_STATUS_CREATED",
      "type": "API_SPECIFIC_TYPE_REGISTER"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
