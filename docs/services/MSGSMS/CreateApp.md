# CreateApp

该接口用于用户创建应用信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/msgsms/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud MSGSMS CreateApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS CreateApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_name": "value",
    "create_sign_and_template": true,
    "enterprise_project_id": "value",
    "enterprise_project_name": "value",
    "region": "value",
    "show_secret": true,
    "up_link_addr": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MSGSMS CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
