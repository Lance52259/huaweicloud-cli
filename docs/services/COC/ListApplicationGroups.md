# ListApplicationGroups

查询分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    最大的返回数量。
  --application_id
    optional    string    query    应用id。
  --code
    optional    string    query    分组code。
  --component_id
    optional    string    query    组件id。
  --id_list
    optional    array<string>    query    分组id集合。
  --marker
    optional    string    query    分页参数，上一页请求最后一个id。
  --name_like
    optional    string    query    分组名称模糊匹配。
```

## 请求示例

1. 执行 `hcloud COC ListApplicationGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplicationGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "code": "value",
    "component_id": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_like": "value"
  }
}
```

```bash
hcloud COC ListApplicationGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    CloudCMDB分配的uuid。
  data.[N].name
    string    名称。
  data.[N].vendor
    string    厂商（默认RMS，可填RMS/ALI/OTHER）。
  data.[N].code
    string    code。
  data.[N].domain_id
    string    租户id。
  data.[N].region_id
    string    region id。
  data.[N].component_id
    string    component id。
  data.[N].application_id
    string    application id。
  data.[N].ep_id
    string    企业项目id。
  data.[N].sync_mode
    string    资源关联模式，MANUAL表示手动关联，AUTO表示智能关联。
  data.[N].rule_tags
    string    关联标签。
  data.[N].relation_configurations.[N].type
    string    配置类型。
  data.[N].relation_configurations.[N].parameters.{*}
    string    配置参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"data\": [\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"vendor\": \"string\",\n      \"code\": \"string\",\n      \"domain_id\": \"string\",\n      \"region_id\": \"string\",\n      \"component_id\": \"string\",\n      \"application_id\": \"string\",\n      \"ep_id\": \"string\",\n      \"sync_mode\": \"string\",\n      \"rule_tags\": \"string\",\n      \"relation_configurations\": [\n        {}\n      ]\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
