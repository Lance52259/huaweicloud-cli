# CreateApp

该接口用于用户创建应用信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/msgsms/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    body    应用名称
  --region
    required    string    body    地域
    1. cn：国内
    2. intl：国际
  --create_sign_and_template
    optional    boolean    body    是否创建测试签名和模板。只有地域为国内时，该字段有效 true：是 false：否
  --enterprise_project_id
    optional    string    body    企业项目ID，默认为0
  --enterprise_project_name
    optional    string    body    企业项目名称，默认为default
  --show_secret
    optional    boolean    body    是否在返回体中显示app_secret字段
  --up_link_addr
    optional    string    body    上行回调地址。只有地域为国内时，
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MSGSMS CreateApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS CreateApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "auto_test789",
    "create_sign_and_template": false,
    "enterprise_project_id": "0",
    "enterprise_project_name": "default",
    "region": "cn",
    "show_secret": true,
    "up_link_addr": "https://localhost/rest/callback"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MSGSMS CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_key
    string    应用KEY
  app_name
    string    应用名称
  id
    string    应用主键ID
  app_secret
    string    Application Secret，应用密钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
