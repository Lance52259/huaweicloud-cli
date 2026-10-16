# ListTemplateDetails

该接口用于用户查询已创建的模板信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_key
    optional    string    query    应用key
  --app_name
    optional    string    query    应用名称
  --end_time
    optional    string    query    结束时间
  --flow_status
    optional    string    query    流程状态
    1. Adopted: 通过
    2. Reviewing: 审核中
    3. Reject: 拒绝
  --has_variable
    optional    string    query    是否存在变量
  --limit
    optional    integer    query    数量
  --offset
    optional    integer    query    偏移量
  --region
    optional    string    query    地域
    1. cn：国内
    2. intl：国际
  --sign_name
    optional    string    query    签名名称
  --sort_dir
    optional    string    query    排序方式
    1. desc：降序
    2. asc：升序
  --sort_key
    optional    string    query    排序字段
  --start_time
    optional    string    query    开始时间
  --template_id
    optional    string    query    模板ID
  --template_name
    optional    string    query    模板名称
  --template_type
    optional    string    query    模板类型
    1. VERIFY_CODE_TYPE: 验证码类
    2. PROMOTION_TYPE: 推广类
    3. NOTIFY_TYPE: 通知类
```

## 请求示例

1. 执行 `hcloud MSGSMS ListTemplateDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS ListTemplateDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_key": "value",
    "app_name": "value",
    "end_time": "value",
    "flow_status": "value",
    "has_variable": "value",
    "limit": 1,
    "offset": 1,
    "region": "value",
    "sign_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "template_id": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

```bash
hcloud MSGSMS ListTemplateDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    模板主键ID，用于获取、修改、删除模板以及查询模板变量的唯一标识
  results.[N].create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  results.[N].update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  results.[N].customer_id
    string    租户customer id
  results.[N].tenant.customer_id
    string    租户custom id
  results.[N].tenant.customer_name
    string    租户custom name
  results.[N].tenant.enterprise_name
    string    租户企业名称
  results.[N].template_name
    string    模板名称
  results.[N].template_id
    string    模板ID
  results.[N].template_type
    string    模板类型
  results.[N].app_name
    string    应用名称
  results.[N].app_key
    string    应用key
  results.[N].sign_id
    string    签名主键id
  results.[N].template_content
    string    模板内容
  results.[N].has_variable
    string    是否有变量
  results.[N].template_desc
    string    申请描述
  results.[N].review_desc
    string    审核意见
  results.[N].review_order
    string    审核人账号
  results.[N].flow_status
    string    流程状态
  results.[N].universal_template
    integer    是否是通用模板
  results.[N].status
    string    模板状态
  results.[N].region
    string    地域
    1. cn：国内
    2. intl：国际
  results.[N].brackets
    string    中括号类型
    支持枚举值：
     CN: 中文类型
     GB: 英文类型
  results.[N].site
    string    站点
  results.[N].urge_status
    string    催审状态
  results.[N].urge_time
    string    催审时间
  results.[N].urge_desc
    string    催审描述
  results.[N].send_country1
    integer    发送国家1
  results.[N].send_country2
    integer    发送国家2
  results.[N].send_country3
    integer    发送国家3
  results.[N].is_support_multiomp
    boolean    是否支持多OMP
  results.[N].country_name
    string    国家名称列表，返回发送国家前三名的国家名称，国家名称间以"~"分隔
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    "string"
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
