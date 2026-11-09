# CreateDesktopNamePolicy

创建桌面名称策略，用于自动生成桌面名称。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-name-policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --digit_number
    required    integer    body    策略后缀有效位数。
  --name_prefix
    required    string    body    策略前缀。
  --policy_name
    required    string    body    策略名称，由数字、字母、中文、下划线组成，必须以字母或下划线开头，长度范围为1~30个字符。
  --single_domain_user_inc
    required    integer    body    是否单用户名递增。
    - 1 单用户名递增。
    - 0 租户递增。
  --start_number
    required    integer    body    策略后缀起始数字。
  --is_default_policy
    optional    boolean    body    是否为默认策略，true默认策略。
  --prefix_truncation_enabled
    optional    boolean    body    当名称前缀加数字长度生成的桌面名称长度超15位时，是否截断名称前缀部分。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateDesktopNamePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDesktopNamePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "digit_number": 2,
    "is_default_policy": false,
    "name_prefix": "abc$DomainUser$12",
    "policy_name": "MyPolicy",
    "prefix_truncation_enabled": false,
    "single_domain_user_inc": 1,
    "start_number": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
