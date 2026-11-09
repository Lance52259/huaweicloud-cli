# ListAuditInfo

查询审计日志信息

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/audit-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
```

## 请求示例

```bash
hcloud TICS ListAuditInfo --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lists.[N].create_user_domain_id
    string    创建者账户id
  lists.[N].create_user_project_id
    string    创建者项目id
  lists.[N].creator_alias_name
    string    创建者别名
  lists.[N].event_end_time
    string    事件结束时间
  lists.[N].event_info
    string    事件信息
  lists.[N].event_start_time
    string    事件开始时间
  lists.[N].event_status
    string    事件状态，NEW.新建,SUBMITING.提交中,ACCEPTED.已接收,DEPLOYING.部署中,RUNNING.运行中,SUCCEEDED.成功,FAILED.失败,TERMINATED.中止,TERMINATING.中止中,PENDING.等待中
  lists.[N].id
    integer    日志记录id
  lists.[N].league_id
    string    联盟id
  lists.[N].sponsor_agent_name
    string    作业发起节点名称
  total
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "create_user_domain_id": "098593b06a80d2a30f5fc004c28f6da0",
      "create_user_project_id": "098593b07680d2a32f62c004a482da10",
      "creator_alias_name": "league_creator",
      "event_end_time": "2022-10-28T07:48:36.000+00:00",
      "event_info": "Partner [league_creator] execute [VFL] job [目录_样本对齐] id:[5dc4ab1bfd664e80ae52d71d8b46472a] , use dataset [{\"league_creator\":\"multidir_true1\",\"dayu002\":\"breast_hetero_mini_guest\"}], consume [10000] millis, [SUCCEEDED]",
      "event_start_time": "2022-10-28T07:48:26.000+00:00",
      "event_status": "SUCCEEDED",
      "id": 73423,
      "league_id": "00a5b6c8ed214c45b7d2f52ca8eb8d86",
      "sponsor_agent_name": "agent_4760"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
