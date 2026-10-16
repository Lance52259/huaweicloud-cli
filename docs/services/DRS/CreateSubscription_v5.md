# CreateSubscription

创建订阅任务。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --enterprise_project_id
    required    string    body    企业项目id
  --name
    required    string    body    任务名称
    约束：任务名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    - 最小长度：4
    - 最大长度：50
  --source_endpoint_info.id
    required    string    body    数据库实例ID
  --description
    optional    string    body    任务描述
  --instance_type
    optional    string    body    实例类型，仅支持rds
  --is_grant_new_agency
    optional    boolean    body    是否创建委托，取值：
    - true：创建
    - false：不创建
    默认为false
  --source_endpoint_info.type
    optional    string    body    数据库实例类型，仅支持mysql
  --tags.[N].key
    optional    string    body    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  --tags.[N].value
    optional    string    body    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
```

## 请求示例

1. 执行 `hcloud DRS CreateSubscription/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateSubscription/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "instance_type": "value",
    "is_grant_new_agency": true,
    "name": "value",
    "source_endpoint_info": {
      "id": "value",
      "type": "value"
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CreateSubscription/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "1caa1fec-ad7f-4281-b0f6-ad41e67a346c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of name is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
