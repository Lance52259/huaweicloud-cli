# ShowHighRiskCommands

查询Redis的高危命令

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/high-risk-commands`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowHighRiskCommands --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commands.[N].origin_name
    string    原高危命令，当前支持的有：keys、flushdb、flushall、hgetall、hkeys、hvals、smembers
  commands.[N].name
    string    当前生效的命令名称，当为空时表示命令禁用，允许修改为30个字符以内数字、字母和下划线的组合
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commands": [
    {
      "name": "newKeys",
      "origin_name": "keys"
    },
    {
      "name": "newFlushdb",
      "origin_name": "flushdb"
    },
    {
      "name": "newFlushall",
      "origin_name": "flushall"
    },
    {
      "name": "newHgetall",
      "origin_name": "hgetall"
    },
    {
      "name": "newHkeys",
      "origin_name": "hkeys"
    },
    {
      "name": "newHvals",
      "origin_name": "hvals"
    },
    {
      "name": "newSmembers",
      "origin_name": "smembers"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
