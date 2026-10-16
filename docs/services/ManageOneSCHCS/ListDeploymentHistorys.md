# ListDeploymentHistorys

查询部署任务执行历史记录列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{deployment_id}}/historys`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --deployment_id
    required    string    path    部署任务ID。
  --execute_user_id
    optional    string    query    部署任务执行人ID。
  --id
    optional    string    query    部署历史ID。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围1-50。
  --name
    optional    string    query    部署历史名称，支持模糊查询。
  --start
    optional    string    query    分页查询的起始位置，默认值为0。
  --status
    optional    string    query    部署历史执行状态，取值范围：FINISHED（已完成）、INIT（待部署）、DEPLOYING（部署中）、ABNORMAL（异常）、STOPPED（已停止）、STOPPING（停止中）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListDeploymentHistorys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDeploymentHistorys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "deployment_id": "value"
  },
  "query": {
    "execute_user_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDeploymentHistorys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "historys": [
    {
      "deployment_id": "60bc0a66-9407-4fd4-94e8-60fd7be8f951",
      "end_at": "2020-01-02 00:00:00",
      "execute_user_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "execute_user_name": "abc_vdcuser",
      "graph_content": "clob",
      "id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "name": "task_20200120",
      "start_at": "2020-01-02 00:00:00",
      "status": "SUCCESS",
      "total_time": "122241123",
      "update_user_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "update_user_name": "abc_vdcuser"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
