# ListScripts

作业脚本列表：自定义脚本。

limit最大为100

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/scripts`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --limit
    required    integer    query    分页参数：每页返回记录个数限制
  --creator
    optional    string    query    创建人
  --enterprise_project_id
    optional    string    query    企业项目id
  --marker
    optional    integer    query    分页参数：上一页最后一个记录id
  --name_like
    optional    string    query    脚本名（模糊）
  --risk_level
    optional    string    query    风险等级
    LOW:低风险
    MEDIUM：中风险
    HIGH：高风险
  --type
    optional    string    query    脚本类型
    SHELL:shell脚本
    PYTHON：python脚本
    BAT：Bat脚本
```

## 请求示例

1. 执行 `hcloud COC ListScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScripts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "creator": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": 1,
    "name_like": "value",
    "risk_level": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    总条数
  data.data.[N].id
    integer    脚本自增id
  data.data.[N].script_uuid
    string    脚本uuid
  data.data.[N].enterprise_project_id
    string    企业项目ID，默认为：0
  data.data.[N].name
    string    脚本名称
  data.data.[N].type
    string    脚本类型
    SHELL:shell脚本
    PYTHON:python脚本
    BAT:bat脚本
  data.data.[N].status
    string    脚本状态
    PENDING_APPROVE:待审批
    APPROVED：正常（审批通过）
    REJECTED：驳回（审批人，驳回该脚本
  data.data.[N].gmt_created
    integer    创建时间
  data.data.[N].gmt_modified
    integer    修改时间
  data.data.[N].creator
    string    创建人
  data.data.[N].creator_id
    string    创建人Id
  data.data.[N].operator
    string    修改人
  data.data.[N].properties.risk_level
    string    风险等级
    LOW:低风险
    MEDIUM:中风险
    HIGH:高风险
  data.data.[N].properties.version
    string    脚本版本号
  data.data.[N].properties.reviewers.[N].reviewer_name
    string    审批人名称（IAM用户名）
  data.data.[N].properties.reviewers.[N].reviewer_id
    string    审批人ID（IAM用户Id）
  data.data.[N].properties.protocol
    string    审批消息通知协议，用于通知审批人
    DEFAULT：默认
    SMS：短信
    EMAIL：邮件
    DING_TALK：钉钉
    WE_LINK：welink
    WECHAT:微信
    CALLNOTIFY：语言
    NOT_TO_NOTIFY：不通知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": [
      {
        "creator": "runbook_notif",
        "creator_id": "e56462d17f334b8789ff0b5b9cca3bb9",
        "enterprise_project_id": 0,
        "gmt_created": 1701314214271,
        "id": 6229,
        "name": "测试111",
        "properties": {
          "reviewers": [],
          "risk_level": "HIGH",
          "version": "1.0.0"
        },
        "script_uuid": "SC20231130111654023511657",
        "status": "APPROVED",
        "type": "SHELL",
        "usage_count": 0
      },
      {
        "creator": "runbook_notif",
        "creator_id": "e56462d17f334b8789ff0b5b9cca3bb9",
        "enterprise_project_id": 0,
        "gmt_created": 1701314090063,
        "id": 6228,
        "name": "测试11",
        "properties": {
          "reviewers": [],
          "risk_level": "LOW",
          "version": "1.0.0"
        },
        "script_uuid": "SC20231130111450026f7f8b2",
        "status": "APPROVED",
        "type": "SHELL",
        "usage_count": 0
      }
    ],
    "total": 70
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
