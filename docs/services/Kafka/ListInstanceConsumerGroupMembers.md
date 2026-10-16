# ListInstanceConsumerGroupMembers

查询指定消费组的消费成员。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    引擎。
  --group
    required    string    path    消费组ID。
  --instance_id
    required    string    path    实例ID。
  --host
    optional    string    query    消费者地址。
  --limit
    optional    integer    query    当次查询返回的最大消费组成员个数，默认值为10，取值范围为1~50。
  --member_id
    optional    string    query    消费者ID。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. 执行 `hcloud Kafka ListInstanceConsumerGroupMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "host": "value",
    "limit": 1,
    "member_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].member_id
    string    成员Id
  members.[N].client_id
    string    客户端Id
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "client_id": "consumer-1",
      "member_id": "consumer-1-6b8ee551-d499-47d4-9beb-ba1527496785"
    },
    {
      "client_id": "consumer-2",
      "member_id": "consumer-2-6b8ee551-d499-47d4-9beb-ba1527491125"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
