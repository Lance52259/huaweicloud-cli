# ListMyActionTemplate

本接口用于查询提交注册过的三方算子列表。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/myactiontemplates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    第三方算子模板的分类。默认分类为FileProcess,MediaProcess,ImageProcess,ContentReview,NotificationProcess,VoiceInteraction
  --limit
    optional    integer    query    分页查询，每页显示的条目数量。
  --offset
    optional    string    query    查询的起始位置。start大于等于1，最大1000，不设置则取默认值1。
  --prefix
    optional    string    query    模板前缀。
  --status
    optional    string    query    第三方算子模板的注册状态。包括init_created, submit_approve, approved_nok, approved_ok, deprecate_approve, deprecated。init_created：已创建，submit_approve：提交审核，approved_nok：审核未通过，approved_ok：审核通过，deprecate_approve：提交禁用审核，deprecated：已禁用。
```

## 请求示例

1. 执行 `hcloud DWR ListMyActionTemplate/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR ListMyActionTemplate/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "limit": 1,
    "offset": "value",
    "prefix": "value",
    "status": "value"
  }
}
```

```bash
hcloud DWR ListMyActionTemplate/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    列表条目数
  action_templates.[N].name
    string    名称。
  action_templates.[N].category
    string    算子分类。默认分类为FileProcess,MediaProcess,ImageProcess,ContentReview,NotificationProcess,VoiceInteraction
  action_templates.[N].register_status
    string    init_created新建，submit_approve等待审核，deprecate_approve申请禁用
  action_templates.[N].provider_name
    string    算子提供方
  action_templates.[N].description
    string    算子描述
  action_templates.[N].create_time
    string    算子创建时间
  action_templates.[N].last_modify_time
    string    最后修改时间
  offset
    integer    下一次查询的起始位置。
  is_truncated
    boolean    表明是否本次返回的结果列表被截断。true：表示本次没有返回全部结果。false：表示本次已经返回了全部结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK  \nDate: Thu, 27 Aug 2020 12:38:10 GMT  \nContent-Length: 100 \nContent-Type: application/json \nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085 \n{ \n    \"count\": 1, \n    \"action_templates\": [{ \n        \"name\": \"OfficePreview\", \n        \"category\": \"Office\", \n        \"register_status\": \"\u003cregister_status\u003e\" \n    }] \n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
