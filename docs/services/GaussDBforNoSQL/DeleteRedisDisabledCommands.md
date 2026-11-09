# DeleteRedisDisabledCommands

删除Redis禁用命令。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "commands": [
      {}
    ],
    "disabled_type": "command",
    "keys": [
      {
        "commands": [
          {}
        ],
        "db_id": "string",
        "key": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL DeleteRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
