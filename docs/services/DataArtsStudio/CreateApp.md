# CreateApp

创建应用。  
支持创建APP， IAM应用。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --apig_instance_id
    optional    string    body    网关实例编号
  --apig_type
    optional    string    body    网关类型
  --app_type
    optional    string    body    应用类型
  --description
    optional    string    body    应用描述
  --name
    optional    string    body    应用名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apig_instance_id": "APIG",
    "apig_type": "APIG",
    "app_type": "APIG",
    "description": "This is the app's description.",
    "name": "app_test_001"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用编号
  name
    string    应用名称
  description
    string    应用描述
  app_key
    string    应用key
  app_secret
    string    应用secret
  register_time
    integer    创建时间
  update_time
    integer    更新时间
  create_user
    string    创建者
  update_user
    string    更新者
  app_type
    string    应用类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_key": "fbbf9462bb434cb4a13ee7d2bb70c418",
  "app_secret": "c1245f01937442e098ffa6ff134cb3dc",
  "app_type": "APP",
  "create_user": "create_user",
  "description": "This is the app's description.",
  "id": "908489209a320df61607355c57c82882",
  "name": "app_test_001",
  "register_time": 1578284788000,
  "update_time": 1578284788000,
  "update_user": "update_user"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
