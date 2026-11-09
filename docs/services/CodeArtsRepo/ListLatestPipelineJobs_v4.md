# ListLatestPipelineJobs

获取流水线的关联的最新任务

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/pipelines/{{pipeline_id}}/latest-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pipeline_id
    required    integer    path    **参数解释：**
     流水线 id。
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
hcloud CodeArtsRepo ListLatestPipelineJobs/v4 --cli-profile=profileName --pipeline_id=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    流水线ID
  status
    string    流水线状态，pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  stages.[N].id
    integer    阶段ID
  stages.[N].name
    string    阶段名称
  stages.[N].sort_id
    integer    阶段顺序ID
  stages.[N].status
    string    阶段状态, pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  stages.[N].jobs.[N].id
    integer    任务ID
  stages.[N].jobs.[N].sha
    string    提交ID
  stages.[N].jobs.[N].ref
    string    分支
  stages.[N].jobs.[N].status
    string    阶段状态, pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  stages.[N].jobs.[N].name
    string    任务名称
  stages.[N].jobs.[N].target_url
    string    任务链接
  stages.[N].jobs.[N].created_at
    string    创建时间
  stages.[N].jobs.[N].updated_at
    string    更新时间
  stages.[N].jobs.[N].started_at
    string    开始时间
  stages.[N].jobs.[N].finished_at
    string    结束时间
  stages.[N].jobs.[N].third_build_id
    string    任务在构建系统中的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 6,
  "stages": [
    {
      "id": 8125,
      "jobs": [
        {
          "created_at": "2025-05-17T11:02:25+08:00",
          "finished_at": "2025-05-17T11:02:56+08:00",
          "id": 31930,
          "name": "任务1",
          "ref": "dev",
          "sha": "1c46c505c84853887efe2ea9ea02a1333bae2237",
          "started_at": "2025-05-17T11:02:25+08:00",
          "status": "success",
          "target_url": "https://example.com/cicd/project/72271b5446614062a01b8be944c9f372/pipeline/detail/724cb378007d4303b91f85161f67d6b0/c9cfdc8b918e44c09ad1cdd8c6b13c78\"",
          "third_build_id": "0ede266890ddd33cff76da30090b9780",
          "updated_at": "2025-05-17T11:02:56+08:00"
        }
      ],
      "name": "external",
      "sort_id": null,
      "status": "success"
    }
  ],
  "status": "success"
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
