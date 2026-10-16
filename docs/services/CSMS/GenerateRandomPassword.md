# GenerateRandomPassword

生成随机密码

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/generate-password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --exclude_characters
    optional    string    body    需要排除的字符
  --exclude_lowercase
    optional    boolean    body    排除小写字母，默认false
  --exclude_numbers
    optional    boolean    body    排除数字，默认false
  --exclude_punctuation
    optional    boolean    body    排除符号，默认false
  --exclude_uppercase
    optional    boolean    body    排除大写字母，默认false
  --include_space
    optional    boolean    body    包含空格，默认false
  --length
    optional    integer    body    长度，默认32
  --password_policy_name
    optional    string    body    策略名称
  --require_each_included_type
    optional    boolean    body    需要每个包含的类型，默认false
```

## 请求示例

1. 执行 `hcloud CSMS GenerateRandomPassword --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS GenerateRandomPassword --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "exclude_characters": "value",
    "exclude_lowercase": true,
    "exclude_numbers": true,
    "exclude_punctuation": true,
    "exclude_uppercase": true,
    "include_space": true,
    "length": 1,
    "password_policy_name": "value",
    "require_each_included_type": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSMS GenerateRandomPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  password
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
