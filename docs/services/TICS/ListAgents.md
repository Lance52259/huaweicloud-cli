# ListAgents

功能描述：用户可以使用该接口获取可信节点信息列表。支持节点名称与联盟名称的模糊查询。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/agents`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud TICS ListAgents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListAgents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TICS ListAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].agent_id
    string    可信节点id
  lists.[N].agent_name
    string    可信节点名称
  lists.[N].create_time
    string    创建时间
  lists.[N].creator_domain_id
    string    创建者租户id
  lists.[N].creator_user_name
    string    创建者名称
  lists.[N].deploy_status
    string    部署状态
    ABNORMAL.正常,RESTARTING.重启中,RESTART_FAILED.重启失败，ROLLBACKING.回滚中，STARTING.启动中，DEPLOYING.创建中,DEPLOY_FAILED.创建失败,DEPLOY_SUCCESS.创建成功,RUNNING.运行中,DELETING.删除中,DELETE_FAILED.删除失败,DELETE_SUCCESS.删除成功,UPGRADING.升级中,UPGRADE_FAILED.升级失败,ROLLBACK.回退中,ROLLBACK_FAILED.回退失败,SUCCESS.成功,FAILED.失败,TO_START.待开始,IN_PROGRESS.进行中
  lists.[N].deploy_type
    string    部署类型 CCE,IEF,EXTERNAL
  lists.[N].deployment_event_information
    string    部署事件状态
  lists.[N].enable_delete
    boolean    是否可删除
  lists.[N].enable_upgrade
    boolean    是否可升级
  lists.[N].image_version
    string    节点镜像版本
  lists.[N].is_high_avail
    boolean    节点是否高可用
  lists.[N].league_id
    string    联盟ID
  lists.[N].league_name
    string    联盟名称
  lists.[N].league_version
    string    联盟版本
  total
    integer    总记录数
```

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
