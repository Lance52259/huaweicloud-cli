# ListExchanges

查询Exchange列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
  --limit
    optional    integer    query    分页查询单页数量，取值范围0~50，默认查询10条。
  --offset
    optional    integer    query    分页查询偏移量，表示从此偏移量开始查询，offset大于等于0，默认从0开始查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RabbitMQ ListExchanges --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ ListExchanges --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RabbitMQ ListExchanges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    当前显示数量
  total
    integer    查询结果总数
  items.[N].durable
    boolean    是否持久化
  items.[N].default
    boolean    是否是默认Exchange
  items.[N].internal
    boolean    是否是内部Exchange
  items.[N].arguments
    object    参数列表
  items.[N].name
    string    Exchange名称
  items.[N].auto_delete
    boolean    是否自动删除
  items.[N].type
    string    **参数解释**：
    Exchange类型。
    **取值范围**：
    - direct：该类型Exchange会将消息路由到Routing Key完全匹配的Queue中。
    - fanout：该类型Exchange会将消息路由到所有与其绑定的Queue中。
    - topic：该类型Exchange将Routing Key进行通配符匹配，然后将消息路由到匹配成功的Queue中。
    - headers：该类型Exchange与Routing Key无关，而与消息中的Headers属性信息相关。Exchange根据消息中的Headers属性键值对和绑定的属性键值对进行匹配，根据匹配情况路由消息。
  items.[N].vhost
    string    所属Vhost
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "arguments": {
        "x-delayed-type": "header"
      },
      "auto_delete": false,
      "default": false,
      "durable": true,
      "internal": false,
      "name": "Exchange-name",
      "type": "direct",
      "vhost": "default"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
