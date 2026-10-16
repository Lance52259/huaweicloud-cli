# DeleteRedisDisabledCommands

删除Redis禁用命令。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --disabled_type
    required    string    body    禁用类型。
  --commands.[N]
    optional    array<string>    body    disabled_type为command时传入该参数。
  --keys.[N].commands.[N]
    optional    array<string>    body    命令列表。
  --keys.[N].db_id
    optional    string    body    key所在的DB。
  --keys.[N].key
    optional    string    body    key名。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "commands": [
      {}
    ],
    "disabled_type": "value",
    "keys": [
      {
        "commands": [
          {}
        ],
        "db_id": "value",
        "key": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
