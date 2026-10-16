# ListTopics

查询设备主题

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    required    integer    path    设备ID
  --instance_id
    required    string    path    实例ID
  --is_private
    optional    integer    query    topic是否为自定义，0为基础topic，1为自定义topic
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --name
    optional    string    query    topic名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --topic_permission
    optional    integer    query    topic权限，0为发布，1为订阅
  --topic_type
    optional    integer    query    topic类型，0为设备类topic，1为产品类topic
```

## 请求示例

1. 执行 `hcloud ROMA ListTopics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListTopics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_private": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "topic_permission": 1,
    "topic_type": 1
  }
}
```

```bash
hcloud ROMA ListTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].id
    integer    TOPIC的ID
  items.[N].name
    string    TOPIC的名称
  items.[N].description
    string    TOPIC描述
  items.[N].permission
    integer    TOPIC权限, 主题权限 0-发布 1-订阅
  items.[N].is_private
    integer    TOPIC类型 0-基础TOPIC 1-用户自定义TOPIC
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
