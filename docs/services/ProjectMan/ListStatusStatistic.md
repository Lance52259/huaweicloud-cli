# ListStatusStatistic

查询迭代下工作项状态的统计数据（处理人维度）

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/status-statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --iteration_id
    required    integer    query    迭代数字id
  --status_id
    required    integer    query    工作项状态数字id
  --tracker_id
    required    integer    query    自定义字段支持的工作项类型 2任务/Task,3缺陷/Bug,7Story
```

## 请求示例

```bash
hcloud ProjectMan ListStatusStatistic --cli-profile=profileName --project_id=value --iteration_id=1 --status_id=1 --tracker_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].user.user_id
    string    用户uuid
  [N].user.user_num_id
    integer    用户数字id
  [N].user.id
    integer    用户id
  [N].user.name
    string    用户名
  [N].user.nick_name
    string    昵称
  [N].item_count
    integer    满足条件的工作项总数
  [N].data.{*}
    integer    工作项对应状态的统计计数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"[\n    {\n        \"user\": {\n            \"user_id\": \"112a642015cf11eca152fa163ec9f6c1\",\n            \"user_num_id\": 5055,\n            \"name\": \"devcloud_devcloud_test_01_05\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874579\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"1139ffb615cf11eca152fa163ec9f6c1\",\n            \"user_num_id\": 5255,\n            \"name\": \"devcloud_devcloud_test_01_test\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874580\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n            \"user_num_id\": 9078,\n            \"nick_name\": \"sstest5\",\n            \"name\": \"devcloud_devcloud_test_01\"\n        },\n        \"item_count\": 2,\n        \"data\": {\n            \"5874581\": 1,\n            \"5874584\": 1\n        }\n    },\n    {\n        \"user\": {\n            \"user_id\": \"D0XCOQMxQ9Nujj9lybk51lFEQzpdpzMc\",\n            \"user_num_id\": 15437,\n            \"name\": \"devcloud_devcloud_test_01_FederationUser\"\n        },\n        \"item_count\": 1,\n        \"data\": {\n            \"5874582\": 2\n        }\n    }\n]"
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
