# ShowApp

该接口用于用户查询应用详情信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/apps/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    应用ID
```

## 请求示例

```bash
hcloud MSGSMS ShowApp --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用主键ID，用于获取、修改应用的唯一标识
  create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  customer_id
    string    租户customer id
  resource_id
    string    租户resource id
  developer_account
    string    租户开发者账号
  app_name
    string    应用名称
  omp_app_name
    string    omp应用名称
  app_key
    string    应用key
  up_link_addr
    string    上行短信地址
  status
    string    应用状态
      CREATED：待上线。应用暂未创建成功，请稍候。
      SUSPENDED：暂停。无法发起业务请求。当客户所发短信内容触发业务违规，或客户申请退订短信业务时，运营经理会将客户短信应用暂停。
      LAUNCHED：正常。应用添加成功，可以正常使用。
      PROCESSING：资源待分配。请联系客户经理或通过工单系统申请配置资源。
  industry
    integer    行业类型
  region
    string    地域
    1. cn：国内
    2. intl：国际
  intl_channel_num
    string    国际/港澳台短信通道号
  enterprise_project_id
    string    企业项目ID
  enterprise_project_name
    string    企业项目名称
  ip_white_list
    string    IP白名单
  app_access_addr
    string    接入地址
  protocol
    string    协议
  platform
    string    平台
  is_support_multiomp
    boolean    是否支持多OMP
  tenant.customer_id
    string    租户custom id
  tenant.customer_name
    string    租户custom name
  tenant.enterprise_name
    string    租户企业名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
