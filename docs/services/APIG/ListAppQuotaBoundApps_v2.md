# ListAppQuotaBoundApps

查询凭据配额已绑定的凭据列表。支持按凭据名称模糊匹配

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-quotas/{{app_quota_id}}/bound-apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_quota_id
    required    string    path    凭据配额编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --app_name
    optional    string    query    APP凭据名称。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListAppQuotaBoundApps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListAppQuotaBoundApps/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_quota_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListAppQuotaBoundApps/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  apps.[N].app_id
    string    APP凭据编号。
  apps.[N].name
    string    APP凭据名称。
  apps.[N].status
    integer    凭据状态：
    - 1：启用
    - 2：禁用
  apps.[N].app_key
    string    APP凭据的key。
  apps.[N].related_domain_id
    string    凭据关联的账号ID。
  apps.[N].related_project_id
    string    凭据关联的项目ID。
  apps.[N].remark
    string    APP凭据描述。
  apps.[N].register_time
    string    创建时间
  apps.[N].update_time
    string    更新时间
  apps.[N].app_quota_id
    string    APP凭据配额编号。
  apps.[N].app_quota_name
    string    配额名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3-255字符
  apps.[N].bound_time
    string    绑定时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "app_key": "9b93db07-4634-4b7a-99d8-869933ed055d",
      "app_quota_name": "ClientQuota_demo",
      "bound_time": "2020-09-19T07:43:11Z",
      "name": "app-demo",
      "register_time": "2020-09-18T09:25:19Z",
      "related_domain_id": "567de8eb7a8742168586e5daf5339965",
      "related_project_id": "123de8eb7a8742168586e5daf5339965",
      "status": 1,
      "update_time": "2020-09-18T09:25:19Z"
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
  "error_msg": "Invalid parameter value,parameterName:app_name. Please refer to the support documentation"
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
  "error_code": "APIG.3093",
  "error_msg": "The App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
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
