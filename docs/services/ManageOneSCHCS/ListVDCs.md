# ListVDCs

查询VDC列表，支持按照region查询，可以查询VDC下级列表，支持分页和排序。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs?start=0&limit=10"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --az_id
    optional    string    query    available zone 标识，长度1-128之间。
  --contain_manager
    optional    boolean    query    是否包含业务主管信息。
  --domain_id
    optional    string    query    域标识，长度在1-36之间。
  --end_time
    optional    string    query    查询结束时间，正确的时间格式例如2017-12-20 08:34:26。
  --is_domain
    optional    string    query    是否为租户，1代表是，0代表不是。
  --level
    optional    integer    query    VDC级别，取值在1-5之间。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在0-1000之间。
  --name
    optional    string    query    VDC名称，长度在0-128之间。
  --query_name
    optional    string    query    过滤字段名称。
  --query_value
    optional    string    query    过滤字段值。
  --region_id
    optional    string    query    地域标识，长度在1-32位，包含数字字母中划线。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，支持按create_at、name字段排序。
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始。
  --start_time
    optional    string    query    查询开始时间，正确的时间格式例如2017-12-20 08:34:26。
  --tag
    optional    string    query    租户类型。
  --upper_vdc_id
    optional    string    query    上级VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --used
    optional    boolean    query    是否查询ECS/EVS使用量。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVDCs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVDCs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "az_id": "value",
    "contain_manager": true,
    "domain_id": "value",
    "end_time": "value",
    "is_domain": "value",
    "level": 1,
    "limit": 1,
    "name": "value",
    "query_name": "value",
    "query_value": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tag": "value",
    "upper_vdc_id": "value",
    "used": true
  }
}
```

```bash
hcloud ManageOneSCHCS ListVDCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 67,
  "vdcs": [
    {
      "az_id": null,
      "create_at": 1704704087000,
      "create_user_id": "17f9a5d6f5834b6488a8dd96978340e2",
      "create_user_name": "bss_admin",
      "description": null,
      "domain_id": "3017a9fca36a4077b62125d0378da6a6",
      "domain_name": "domain_th",
      "ecs_used": 0,
      "enabled": true,
      "enterprise_id": null,
      "enterprise_project_id": null,
      "evs_used": 0,
      "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
      "id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "idp_name": null,
      "ldap_id": null,
      "level": 1,
      "name": "domain_th",
      "project_count": 0,
      "region_id": null,
      "tag": "vdc",
      "third_id": null,
      "third_type": "0",
      "top_vdc_id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": "2024-01-08 08:54:47.0"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
