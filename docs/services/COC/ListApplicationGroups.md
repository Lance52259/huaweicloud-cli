# ListApplicationGroups

查询分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListApplicationGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplicationGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListApplicationGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
