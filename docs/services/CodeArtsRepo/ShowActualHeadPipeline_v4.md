# ShowActualHeadPipeline

获取合并请求关联的最新流水线

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/actual-head-pipeline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowActualHeadPipeline/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    integer    流水线ID
  data.web_url
    string    流水线链接
  data.sha
    string    commit id
  data.ref
    string    分支
  data.status
    string    流水线状态，pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  data.created_at
    string    流水线创建时间
  data.updated_at
    string    流水线更新时间
  data.started_at
    string    流水线开始时间
  data.finished_at
    string    流水线结束时间
  data.repository_id
    integer    仓库ID
  data.is_invalid
    boolean    流水线是否失效
  data.type
    string    流水线类型，MERGE REQUEST代表为合并请求触发的流水线
  data.stages.[N].id
    integer    阶段ID
  data.stages.[N].repository_id
    integer    仓库ID
  data.stages.[N].pipeline_id
    integer    流水线ID
  data.stages.[N].name
    string    阶段名称
  data.stages.[N].sort_id
    integer    阶段顺序id
  data.stages.[N].status
    string    阶段状态, pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  data.is_latest
    boolean    是否是最近一条流水线
  data.trigger_user
    string    触发的用户
  data.all_job_finished
    boolean    是否所有job都运行完成
  is_valid
    boolean    最新的commit是否有对应的流水线
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "all_job_finished": true,
    "created_at": "2024-12-12T20:47:46+08:00",
    "finished_at": "2024-12-12T20:47:47+08:00",
    "id": 8125,
    "is_invalid": null,
    "is_latest": true,
    "ref": "master",
    "repository_id": 2111976239,
    "sha": "5167228a3d13f9d59f969104c6fc4dbb38f7b5cc",
    "stages": [
      {
        "id": 12625,
        "name": "CodeArtsCheck",
        "pipeline_id": 8125,
        "repository_id": 2111976239,
        "sort_id": null,
        "status": "failed"
      }
    ],
    "started_at": "2024-12-12T20:47:47+08:00",
    "status": "failed",
    "trigger_user": null,
    "type": "MERGE REQUEST",
    "updated_at": "2024-12-12T20:47:47+08:00",
    "web_url": "https://example.com/72271b5446614062a01b8be944c9f372/hxb11222/pipelines/8125"
  },
  "is_valid": true
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000002",
  "error_msg": "认证信息无法识别"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
