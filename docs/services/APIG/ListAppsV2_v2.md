# ListAppsV2

查询APP列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --app_key
    optional    string    query    APP凭据的key。
  --creator
    optional    string    query    APP的创建者。
    - USER：用户自行创建
    - MARKET：[云商店分配](tag:hws)[暂未使用](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
  --id
    optional    string    query    APP编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --name
    optional    string    query    APP名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name
  --related_domain_id
    optional    string    query    凭据关联的账号ID。
  --related_project_id
    optional    string    query    凭据关联的项目ID。
  --status
    optional    integer    query    APP状态。
    - 1：有效
```

## 请求示例

1. 执行 `hcloud APIG ListAppsV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListAppsV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_key": "value",
    "creator": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "related_domain_id": "value",
    "related_project_id": "value",
    "status": 1
  }
}
```

```bash
hcloud APIG ListAppsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  apps.[N]
    array<string>    APP列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_key": "ee8f878c252747028f07eb116c2cd91b",
      "app_secret": "416************ab8",
      "app_type": "apig",
      "bind_num": 0,
      "creator": "USER",
      "id": "356de8eb7a8742168586e5daf5339965",
      "name": "app_demo",
      "register_time": "2020-08-03T13:09:13Z",
      "related_domain_id": "146de8eb7a8742168586e5daf5339965",
      "related_project_id": "288de8eb7a8742168586e5daf5339965",
      "remark": "Demo app",
      "status": 1,
      "update_time": "2020-08-03T13:09:13Z"
    },
    {
      "app_key": "840b8b5b1efc4ec686639759c2c584da",
      "app_secret": "0a4************c6e",
      "bind_num": 3,
      "creator": "USER",
      "id": "9ed8b7fe84224de681e7d7a5587e76dc",
      "name": "app_001",
      "register_time": "2020-03-28T11:09:06Z",
      "status": 1,
      "update_time": "2020-05-27T10:38:03.133586Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
