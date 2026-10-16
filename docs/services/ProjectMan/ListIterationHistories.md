# ListIterationHistories

查看迭代历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/iterations/{{iteration_id}}/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --iteration_id
    required    integer    path    迭代id
  --limit
    optional    integer    query    每页数量，最大为100
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud ProjectMan ListIterationHistories --cli-profile=profileName --iteration_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  histories.[N].iteration_id
    string    迭代ID
  histories.[N].project_id
    string    项目ID
  histories.[N].operator.user_id
    string    用户uuid
  histories.[N].operator.user_name
    string    用户名
  histories.[N].operator.nick_name
    string    昵称
  histories.[N].operator.domain_id
    string    租户uuid
  histories.[N].operator.domain_name
    string    租户名
  histories.[N].operate
    string    操作类型
  histories.[N].operate_time
    string    操作时间
  histories.[N].details.[N].operate_field_name
    string    变更的字段
  histories.[N].details.[N].new_value
    string    操作后的值
  histories.[N].details.[N].old_value
    string    操作前的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 1,\n  \"histories\": [\n    {\n      \"iteration_id\": 123454,\n      \"project_id\": \"19274e1adffb4cc0b866ef6dd3ad0100\",\n      \"operator\": {\n        \"user_id\": \"0a938608ac00f2271f2ec01cccb94c19\",\n        \"user_name\": \"Banna\",\n        \"nick_name\": \"红海\",\n        \"domain_id\": \"9b33eb1d219140fea54d3b5ac689b073\",\n        \"domain_name\": \"devcloud_test\"\n      },\n      \"operate\": \"NEW\",\n      \"operate_time\": \"1665473746000\",\n      \"details\": [\n        {\n          \"operate_field_name\": \"name\",\n          \"old_value\": null,\n          \"new_value\": \"test\"\n        },\n        {\n          \"operate_field_name\": \"description\",\n          \"old_value\": null,\n          \"new_value\": null\n        },\n        {\n          \"operate_field_name\": \"end_time\",\n          \"old_value\": null,\n          \"new_value\": \"1664380800000\"\n        },\n        {\n          \"operate_field_name\": \"status\",\n          \"old_value\": null,\n          \"new_value\": \"0\"\n        },\n        {\n          \"operate_field_name\": \"begin_time\",\n          \"old_value\": null,\n          \"new_value\": \"1663776000000\"\n        },\n        {\n          \"operate_field_name\": \"program_version_id\",\n          \"old_value\": null,\n          \"new_value\": \"-1\"\n        }\n      ]\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
