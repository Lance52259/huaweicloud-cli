# GenerateRandomPassword

生成随机密码

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/generate-password`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS GenerateRandomPassword --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS GenerateRandomPassword --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "exclude_characters": "string",
    "exclude_lowercase": true,
    "exclude_numbers": true,
    "exclude_punctuation": true,
    "exclude_uppercase": true,
    "include_space": true,
    "length": 0,
    "password_policy_name": "string",
    "require_each_included_type": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS GenerateRandomPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
