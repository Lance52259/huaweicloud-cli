# UpdateAppV2

修改指定APP的信息。其中可修改的属性为：name、remark、related_domain_id、related_project_id，当支持用户自定义key和secret的开关开启时，app_key和app_secret也支持修改，其它属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --name
    required    string    body    APP的名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --app_key
    optional    string    body    APP凭据的key。支持英文，数字，“_”，“-”，且只能以英文或数字开头，8 ~ 200个字符。
  --app_secret
    optional    string    body    密钥。支持英文，数字，“_”，“-”，“!”，“@”，“#”，“$”，“%”，且只能以英文或数字开头，8 ~ 128个字符。
  --related_domain_id
    optional    string    body    凭据关联的账号ID。
  --related_project_id
    optional    string    body    凭据关联的项目ID。
  --remark
    optional    string    body    APP描述。字符长度不能大于255。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG UpdateAppV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateAppV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_key": "app_key_sample",
    "app_secret": "ap************le",
    "name": "app_001",
    "related_domain_id": "c90f12a0f1ee43bc90a1f4d17bce35bc",
    "related_project_id": "a10f12a0f1ee43bc90a1f4d17bce35aa",
    "remark": "APP1"
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdateAppV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    编号
  name
    string    名称
  remark
    string    描述
  creator
    string    APP的创建者
    - USER：用户自行创建
    - MARKET：云商店分配
    
    暂不支持MARKET
  update_time
    string    更新时间
  app_key
    string    APP凭据的key。
  related_domain_id
    string    凭据关联的账号ID。
  related_project_id
    string    凭据关联的项目ID。
  app_secret
    string    密钥
  register_time
    string    注册时间
  status
    integer    状态
      - 1： 有效
  app_type
    string    APP的类型。
    - apig：APIG凭据应用
    
    默认apig，暂不支持其他类型
  roma_app_type
    string    ROMA_APP的类型：
    - subscription：订阅应用
    - integration：集成应用
    
    暂不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_key": "ee8f878c252747028f07eb116c2cd91b",
  "app_secret": "416************ab8",
  "app_type": "apig",
  "creator": "USER",
  "id": "356de8eb7a8742168586e5daf5339965",
  "name": "app_demo",
  "register_time": "2020-08-03T13:09:13",
  "related_domain_id": "123de8eb7a8742168586e5daf5339965",
  "related_project_id": "567de8eb7a8742168586e5daf5339965",
  "remark": "Demo app",
  "status": 1,
  "update_time": "2020-08-03T13:21:48.381148828Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3002",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
