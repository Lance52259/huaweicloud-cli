# UpdateInstanceUser

修改用户参数

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`PUT /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎的类型。
  --instance_id
    required    string    path    实例ID。
  --user_name
    required    string    path    用户名称。
  --new_password
    optional    string    body    用户新密码。
    
    不能与名称或倒序的名称相同。
    复杂度要求：
    - 输入长度为8到32位的字符串。
    - 必须包含如下四种字符中的三种组合：
      - 小写字母
      - 大写字母
      - 数字
      - 特殊字符包括（`~!@#$%^&*()-_=+\|[{}]:'",<.>/?）和空格，并且不能以-开头
  --user_desc
    optional    string    body    用户描述。
  --user_name
    optional    string    body    用户名。
```

## 请求示例

1. 执行 `hcloud Kafka UpdateInstanceUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka UpdateInstanceUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "new_password": "value",
    "user_desc": "value",
    "user_name": "value"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Kafka UpdateInstanceUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
