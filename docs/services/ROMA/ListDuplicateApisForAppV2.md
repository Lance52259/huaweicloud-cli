# ListDuplicateApisForAppV2

查询指定APP下路径冲突的api列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/app-auths/duplicate-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    required    string    query    应用id
```

## 请求示例

```bash
hcloud ROMA ListDuplicateApisForAppV2 --cli-profile=profileName --project_id=value --instance_id=value --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  apis.[N].req_method
    string    请求方式
  apis.[N].req_uri
    string    API的访问地址
  apis.[N].match_mode
    string    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  apis.[N].duplicated_apis.[N].api_id
    string    API ID
  apis.[N].duplicated_apis.[N].api_name
    string    API名称
  apis.[N].duplicated_apis.[N].group_name
    string    分组名称
  apis.[N].duplicated_apis.[N].group_id
    string    分组ID
  apis.[N].duplicated_apis.[N].remark
    string    API描述
  apis.[N].duplicated_apis.[N].api_type
    string    api类型：
    - self-owned：自有API
    - authorized：授权API
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "duplicated_apis": [
        {
          "api_id": "e25fcb255a664e80aa40759d37d043e9",
          "api_name": "api_demo",
          "api_type": "self-owned",
          "group_id": "86d75a6b1d6c4cca99e1bed795074167",
          "group_name": "DEFAULT"
        },
        {
          "api_id": "d41f91f14ecc476fa9bdef54afb37f06",
          "api_name": "api_demo_duplicate",
          "api_type": "self-owned",
          "group_id": "c3053da9dcd54ffba3bf6e0fb7721a82",
          "group_name": "EchoDemo"
        }
      ],
      "match_mode": "NORMAL",
      "req_method": "GET",
      "req_uri": "/test/function"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_name. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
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
