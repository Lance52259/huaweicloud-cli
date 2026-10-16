# ListTraces

通过事件列表查询接口，可以查出系统记录的7天内资源操作记录。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/traces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --trace_type
    required    string    query    标识审计事件类型。
    目前支持管理类事件（system）和数据类事件（data）。
    默认值为"system"。
  --access_key_id
    optional    string    query    标示查询事件列表对应的访问密钥ID。包含临时访问凭证和永久访问密钥。
  --enterprise_project_id
    optional    string    query    标示查询事件列表对应的企业项目ID。
  --from
    optional    integer    query    标识查询事件列表的起始时间戳（timestamp，为标准UTC时间，毫秒级，13位数字，不包括传入时间）默认为上一小时的时间戳。查询条件from与to配套使用。
  --limit
    optional    integer    query    标示查询事件列表中限定返回的事件条数。不传时默认10条，最大值200条。
  --next
    optional    string    query    取值为响应中中marker的值，用于标识查询事件的起始时间（自此条事件的记录时间起，向更早时间查询）。
    可以与“from”、“to”结合使用。
    最终的查询条件取两组时间条件的交集。
  --resource_id
    optional    string    query    标示查询事件列表对应的云服务资源ID。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
  --resource_name
    optional    string    query    标示查询事件列表对应的的资源名称。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
    说明：该字段可能包含大写字母。
  --resource_type
    optional    string    query    标示查询事件列表对应的资源类型。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
  --service_type
    optional    string    query    标识查询事件列表对应的云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
    已对接的云服务列表参见《云审计服务用户指南》“支持的服务”章节。
  --to
    optional    integer    query    标识查询事件列表的结束时间戳（timestamp，为标准UTC时间，毫秒级，13位数字，不包括传入时间）默认为当前时间戳。查询条件to与from配套使用。
  --trace_id
    optional    string    query    标示某一条事件的事件ID。当传入这个查询条件时，其他查询条件自动不生效。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
  --trace_name
    optional    string    query    标示查询事件列表对应的事件名称。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
    说明：该字段可能包含大写字母。
  --trace_rating
    optional    string    query    标示查询事件列表对应的事件等级目前有三种：正常(normal), 警告(warning),事故(incident)。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
  --tracker_name
    optional    string    query    当"trace_type"字段值为"system"时，该字段值默认为"system"。
    当"trace_type"字段值为"data"时，该字段值可以传入数据类追踪器名称，达到筛选某个数据类追踪器下的数据事件目的。
  --user
    optional    string    query    标识特定用户名称，用以查询该用户下的所有事件。
    当"trace_type"字段值为"system"时，该字段筛选有效"。
```

## 请求示例

1. 执行 `hcloud CTS ListTraces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CTS ListTraces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_key_id": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "limit": 1,
    "next": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "service_type": "value",
    "to": 1,
    "trace_id": "value",
    "trace_name": "value",
    "trace_rating": "value",
    "trace_type": "value",
    "tracker_name": "value",
    "user": "value"
  }
}
```

```bash
hcloud CTS ListTraces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traces.[N].resource_id
    string    标识事件对应的云服务资源ID。
  traces.[N].trace_name
    string    标识查询事件列表对应的事件名称。由0-9,a-z,A-Z,'-','.','_',组成，长度为1～64个字符，且以首字符必须为字母。
  traces.[N].trace_rating
    string    标识事件等级，目前有三种：正常（normal），警告（warning），事故（incident）。
  traces.[N].trace_type
    string    标识事件发生源头类型，管理类事件主要包括API调用（ApiCall），Console页面调用（ConsoleAction）和系统间调用（SystemAction）。
    数据类事件主要包括ObsSDK，ObsAPI。
  traces.[N].request
    string    标识事件对应接口请求内容，即资源操作请求体。
  traces.[N].response
    string    记录用户请求的响应，标识事件对应接口响应内容，即资源操作结果返回体。
  traces.[N].code
    string    记录用户请求的响应，标识事件对应接口返回的HTTP状态码。
  traces.[N].api_version
    string    标识事件对应的云服务接口版本。
  traces.[N].message
    string    标识其他云服务为此条事件添加的备注信息。
  traces.[N].record_time
    integer    标识云审计服务记录本次事件的时间戳。
  traces.[N].trace_id
    string    标识事件的ID，由系统生成的UUID。
  traces.[N].time
    integer    标识事件产生的时间戳。
  traces.[N].user.id
    string    用户ID，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  traces.[N].user.name
    string    用户名称。
  traces.[N].user.user_name
    string    用户名称。
  traces.[N].user.domain.id
    string    账号ID，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  traces.[N].user.domain.name
    string    账号名称。
  traces.[N].user.account_id
    string    账号ID，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  traces.[N].user.access_key_id
    string    访问密钥ID。
  traces.[N].user.principal_urn
    string    操作用户身份的 URN。
    如果是 IAM 用户身份，格式如 iam::<account-id>:user:<user-name>。
    如果是 IAM 委托会话 身份，格式如 sts::<account-id>:assumed-agency:<agency-name>/<agency-session-name>。
    如果是 IAM 联邦身份，格式如 sts::<account-id>:external-user:<idp_id>/<user-session-name>。
  traces.[N].user.principal_id
    string    操作用户身份Id。
    - 如果是 IAM 用户身份，格式为 <user-id>。
    - 如果是 IAM 委托会话身份，格式为 <agency-id>:<agency-session-name>。
    - 如果是 IAM 联邦身份，格式为 <idp_id>:<user-session-name>
  traces.[N].user.principal_is_root_user
    string    是否是根用户。
    - 值为“true”时，表示操作者是根用户。
    - 值为“false”时，表示操作者是委托会话身份、联邦身份或非根用户的 IAM 用户。
  traces.[N].user.type
    string    操作者身份类型。
  traces.[N].user.invoked_by.[N]
    array<string>    发出请求的服务的名称。控制台操作时为["service.console" ]
  traces.[N].user.session_context.attributes.created_at
    string    颁发临时安全凭证时的时间（timestamp，为标准UTC时间，毫秒级，13位数字）。
  traces.[N].user.session_context.attributes.mfa_authenticated
    string    是否已经通过MFA身份认证。
  traces.[N].service_type
    string    标识查询事件列表对应的云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
  traces.[N].resource_type
    string    查询事件列表对应的资源类型。
  traces.[N].source_ip
    string    标识触发事件的租户IP。
  traces.[N].resource_name
    string    标识事件对应的资源名称。
  traces.[N].request_id
    string    记录本次请求的request id
  traces.[N].location_info
    string    记录本次请求出错后，问题定位所需要的辅助信息。
  traces.[N].endpoint
    string    云资源的详情页面
  traces.[N].resource_url
    string    云资源的详情页面的访问链接（不含endpoint）
  traces.[N].enterprise_project_id
    string    标识资源所在的企业项目ID。
  traces.[N].resource_account_id
    string    标识资源所在的账号ID。仅在跨租户操作资源时有值。
  traces.[N].read_only
    boolean    标识用户请求是不是只读。
  traces.[N].operation_id
    string    记录事件对应的操作ID。
  meta_data.count
    integer    标识本次查询事件列表返回的事件记录的总条数。
  meta_data.marker
    string    标识本次查询事件列表返回的最后一个事件ID。可以使用这个参数返回值作为分页请求参数next的值，如果marker返回为null，则表示当前请求条件下查询事件列表已经全部返回没有下一页。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_data": {
    "count": 2,
    "marker": "e001ccb8-bc09-11e6-b2cc-2640a43cc6e8"
  },
  "traces": [
    {
      "api_version": "2.0",
      "code": 200,
      "record_time": 1481066128032,
      "resource_id": "d502809d-0d1d-41ce-9690-784282142ccc",
      "resource_name": "192.144.163.1",
      "resource_type": "eip",
      "response": {
        "code": "VPC.0514",
        "message": "Update port fail."
      },
      "service_type": "VPC",
      "time": 1472148708232,
      "trace_id": "e001ccb9-bc09-11e6-b00b-4b2a61338db6",
      "trace_name": "deleteEip",
      "trace_rating": "warning",
      "trace_type": "ConsoleAction",
      "user": {
        "domain": {
          "id": "ded649d814464428ba89d04d7955c93e",
          "name": "xxx"
        },
        "name": "xxx"
      }
    },
    {
      "api_version": "2.0",
      "code": 200,
      "record_time": 1481066128032,
      "resource_id": "d502809d-0d1d-41ce-9690-784282142ccc",
      "resource_name": "192.144.163.1",
      "resource_type": "eip",
      "response": {
        "code": "VPC.0514",
        "message": "Update port fail."
      },
      "service_type": "VPC",
      "time": 1472148708232,
      "trace_id": "e001ccb8-bc09-11e6-b2cc-2640a43cc6e8",
      "trace_name": "deleteEip",
      "trace_rating": "warning",
      "trace_type": "ConsoleAction",
      "user": {
        "domain": {
          "id": "ded649d814464428ba89d04d7955c93e",
          "name": "xxx"
        },
        "name": "xxx"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
