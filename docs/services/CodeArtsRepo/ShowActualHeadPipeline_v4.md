# ShowActualHeadPipeline

获取合并请求关联的最新流水线

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/actual-head-pipeline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
