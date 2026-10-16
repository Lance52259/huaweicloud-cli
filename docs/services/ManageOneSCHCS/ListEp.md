# ListEp

查询企业项目列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/v1.0/enterprise-projects"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|30次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-region-from
    optional    string    header    Token类型，取值regionId。Scope为project的token必须携带此参数，如cn-north-1。
  --auth_action
    optional    string    query    获取有 action 权限的企业项目列表，多个时使用逗号分隔，最多支持10个action。仅在 query_type 取值为 auth 时生效。
  --contain_default
    optional    boolean    query    是否包含默认企业项目。管理侧统计页面查询不包含。
  --contain_not_authorize
    optional    boolean    query    企业项目列表列表是否包含不可以变更授权的企业项目。
  --domain_id
    optional    string    query    租户ID，op_service 权限必须携带此参数。
  --federation
    optional    string    query    是否开通云联邦。
  --federation_system
    optional    string    query    开通云联邦的系统类型，支持 HWS、HCSO、CTC。
  --id
    optional    string    query    企业项目ID，0表示搜索默认企业项目。
  --ids
    optional    string    query    企业项目ID列表，以逗号分隔，最大支持100个。
  --inherit
    optional    boolean    query    是否查询下级VDC企业项目，仅针对 VDC_ID 参数生效。
  --limit
    optional    string    query    查询记录数默认为1000，limit最多为1000, 最小值为1。
  --name
    optional    string    query    企业项目名称，支持全模糊搜索。
  --offset
    optional    string    query    索引位置，从offset指定的下一条数据开始查询，必须为数字，不能为负数，默认为0，最大支持1000000000。
  --project_id
    optional    string    query    资源空间 ID，查询指定资源空间下的企业项目列表。
  --query_type
    optional    string    query    查询类型。取值 auth、auths 和 list，默认取值 auth。auth 表示查询登录用户有权限的企业项目列表；auths 表示查询用户授权的所有企业项目列表；list 表示查询企业项目列表。
  --quota_unit_id
    optional    string    query    配额单元ID。
  --sort_dir
    optional    string    query    排序方向，取值 asc 和 desc, 默认取值 desc。
  --sort_key
    optional    string    query    排序字段，取值 created_at， updated_at 和 name，默认取值 created_at。
  --status
    optional    integer    query    企业项目状态，取值为1和2，1为启用状态，2为停用状态。当前不支持停用状态，默认取值1。
  --type
    optional    string    query    企业项目类型，取值为 prod 和 poc。当前不支持 poc 类型，默认取值 prod。
  --vdc_id
    optional    string    query    VDC ID，查询指定VDC下的企业项目列表，授权时使用，仅支持具有管理企业项目的action的用户能使用该参数。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListEp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListEp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "auth_action": "value",
    "contain_default": true,
    "contain_not_authorize": true,
    "domain_id": "value",
    "federation": "value",
    "federation_system": "value",
    "id": "value",
    "ids": "value",
    "inherit": true,
    "limit": "value",
    "name": "value",
    "offset": "value",
    "project_id": "value",
    "query_type": "value",
    "quota_unit_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1,
    "type": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListEp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "delete_flag": true,
      "description": "hello world!",
      "domain_id": "domainId",
      "domain_name": "xxx",
      "eps_federations": [
        "-1062080391",
        "417050500"
      ],
      "hcs_federation": false,
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "project_federation": false,
      "project_id": "projectId",
      "project_name": "xxx",
      "quota_unit_type": "default",
      "remote_status": [
        {
          "account_id": "xx",
          "eps_status": true
        }
      ],
      "status": 1,
      "type": "prod",
      "updated_at": "2018-05-28T02:21:36Z",
      "vdc_federation": true,
      "vdc_id": "vdcId",
      "vdc_name": "xxx"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
