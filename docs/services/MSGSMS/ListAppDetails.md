# ListAppDetails

该接口用于用户查询已创建的应用信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    optional    string    query    应用名称
  --end_time
    optional    string    query    结束时间
  --limit
    optional    integer    query    数量
  --offset
    optional    integer    query    偏移量
  --region
    optional    string    query    地域
    1. cn：国内
    2. intl：国际
  --sort_dir
    optional    string    query    排序方式
    1. desc：降序
    2. asc：升序
  --sort_key
    optional    string    query    排序字段
  --start_time
    optional    string    query    开始时间
  --status
    optional    string    query    应用状态
      1. CREATED：待上线。应用暂未创建成功，请稍候。
      2. SUSPENDED：暂停。无法发起业务请求。当客户所发短信内容触发业务违规，或客户申请退订短信业务时，运营经理会将客户短信应用暂停。
      3. LAUNCHED：正常。应用添加成功，可以正常使用。
      4. PROCESSING：资源待分配。请联系客户经理或通过工单系统申请配置资源。
```

## 请求示例

1. 执行 `hcloud MSGSMS ListAppDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS ListAppDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "region": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud MSGSMS ListAppDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    应用主键ID，用于获取、修改应用的唯一标识
  results.[N].create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  results.[N].update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  results.[N].customer_id
    string    租户customer id
  results.[N].resource_id
    string    租户resource id
  results.[N].developer_account
    string    租户开发者账号
  results.[N].app_name
    string    应用名称
  results.[N].omp_app_name
    string    omp应用名称
  results.[N].app_key
    string    应用key
  results.[N].up_link_addr
    string    上行短信地址
  results.[N].status
    string    应用状态
      CREATED：待上线。应用暂未创建成功，请稍候。
      SUSPENDED：暂停。无法发起业务请求。当客户所发短信内容触发业务违规，或客户申请退订短信业务时，运营经理会将客户短信应用暂停。
      LAUNCHED：正常。应用添加成功，可以正常使用。
      PROCESSING：资源待分配。请联系客户经理或通过工单系统申请配置资源。
  results.[N].industry
    integer    行业类型
  results.[N].region
    string    地域
    1. cn：国内
    2. intl：国际
  results.[N].intl_channel_num
    string    国际/港澳台短信通道号
  results.[N].enterprise_project_id
    string    企业项目ID
  results.[N].enterprise_project_name
    string    企业项目名称
  results.[N].ip_white_list
    string    IP白名单
  results.[N].app_access_addr
    string    接入地址
  results.[N].protocol
    string    协议
  results.[N].platform
    string    平台
  results.[N].is_support_multiomp
    boolean    是否支持多OMP
  results.[N].tenant.customer_id
    string    租户custom id
  results.[N].tenant.customer_name
    string    租户custom name
  results.[N].tenant.enterprise_name
    string    租户企业名称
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
