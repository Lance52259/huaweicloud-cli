# ShowTemplate

该接口用于用户查询已创建的模板详情。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/templates/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    模板ID
```

## 请求示例

```bash
hcloud MSGSMS ShowTemplate --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板主键ID，用于获取、修改、删除模板以及查询模板变量的唯一标识
  create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  customer_id
    string    租户customer id
  tenant.customer_id
    string    租户custom id
  tenant.customer_name
    string    租户custom name
  tenant.enterprise_name
    string    租户企业名称
  template_name
    string    模板名称
  template_id
    string    模板ID
  template_type
    string    模板类型
  app_name
    string    应用名称
  app_key
    string    应用key
  sign_id
    string    签名主键id
  template_content
    string    模板内容
  has_variable
    string    是否有变量
  template_desc
    string    申请描述
  review_desc
    string    审核意见
  review_order
    string    审核人账号
  flow_status
    string    流程状态
  universal_template
    integer    是否是通用模板
  status
    string    模板状态
  region
    string    地域
    1. cn：国内
    2. intl：国际
  brackets
    string    中括号类型
    支持枚举值：
     CN: 中文类型
     GB: 英文类型
  site
    string    站点
  urge_status
    string    催审状态
  urge_time
    string    催审时间
  urge_desc
    string    催审描述
  send_country1
    integer    发送国家1
  send_country2
    integer    发送国家2
  send_country3
    integer    发送国家3
  is_support_multiomp
    boolean    是否支持多OMP
  country_name
    string    国家名称列表，返回发送国家前三名的国家名称，国家名称间以"~"分隔
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
