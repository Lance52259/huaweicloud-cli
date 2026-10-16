# ShowMqsInstanceTopicAccessPolicy

查询Topic权限。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/{{topic_name}}/accesspolicy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topic_name
    required    string    path    topic名称。
  --limit
    optional    string    query    分页查询大小。
  --offset
    optional    string    query    分页查询偏移量。
```

## 请求示例

1. 执行 `hcloud ROMA ShowMqsInstanceTopicAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ShowMqsInstanceTopicAccessPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic_name": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud ROMA ShowMqsInstanceTopicAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    topic名称。
  policies.[N].owner
    boolean    是否为创建topic时所选择的应用。
  policies.[N].user_name
    string    应用ID。
  policies.[N].access_policy
    string    权限类型。
      - all：发布+订阅
      - pub：发布
      - sub：订阅
  policies.[N].app_name
    string    应用名称。
  policies.[N].tag
    string    权限类型对应的标签。
  total
    integer    权限策略的总数。
  size
    integer    查询权限策略的数量。
  operation
    string    topic名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "topic-test",
  "operation": "topic-test",
  "policies": [
    {
      "access_policy": "pub",
      "app_name": "topic test",
      "owner": true,
      "tag": "11 || 22 || aa || bb",
      "user_name": "c5abd910-02b1-4bc4-b587-c3fe4c49dab9"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
