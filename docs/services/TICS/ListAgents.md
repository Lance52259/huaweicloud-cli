# ListAgents

功能描述：用户可以使用该接口获取可信节点信息列表。支持节点名称与联盟名称的模糊查询。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
  --agent_name
    optional    string    query    可信节点名称
  --league_name
    optional    string    query    联盟名称
```

## 请求示例

1. 执行 `hcloud TICS ListAgents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListAgents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_name": "value",
    "league_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud TICS ListAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "agent_id": "22a38e92ef7e4284b666b2a14bc29462",
      "agent_name": "agent_7819",
      "create_time": "2022-10-08T08:54:26.000+00:00",
      "creator_domain_id": "098593b06a80d2a30f5fc004c28f6da0",
      "creator_user_name": "user01",
      "deploy_status": "RUNNING",
      "deploy_type": "CCE",
      "deployment_event_information": "Closing agent container",
      "enable_delete": false,
      "enable_upgrade": false,
      "highAvail": false,
      "image_version": "1.15.1",
      "is_high_avail": false,
      "league_id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "league_name": "test",
      "league_version": "1.15.1"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
