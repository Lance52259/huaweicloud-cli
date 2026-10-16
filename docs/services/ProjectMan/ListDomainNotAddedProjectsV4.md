# ListDomainNotAddedProjectsV4

获取租户没有加入的项目

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/domain/not-added`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的数量,每页最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量,offset是limit的整数倍，limit=10,offset=0,10,20...
```

## 请求示例

```bash
hcloud ProjectMan ListDomainNotAddedProjectsV4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].project_num_id
    integer    项目数字id
  projects.[N].project_id
    string    项目id
  projects.[N].project_name
    string    项目名
  projects.[N].description
    string    项目描述
  projects.[N].created_time
    integer    项目创建时间
  projects.[N].updated_time
    integer    项目更新时间
  projects.[N].project_type
    string    项目类型
  projects.[N].creator.user_num_id
    integer    创建人numId
  projects.[N].creator.user_id
    string    创建人id
  projects.[N].creator.user_name
    string    创建人姓名
  projects.[N].creator.domain_id
    string    创建人租户id
  projects.[N].creator.domain_name
    string    创建人租户名称
  projects.[N].creator.nick_name
    string    创建人租户昵称
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"projects\": [\n    {\n      \"project_num_id\": 3056544,\n      \"project_id\": \"e2da96a5d2c845e284f0ad47f8ca8cb1\",\n      \"project_name\": \"dsadasdsasss\",\n      \"description\": \"这是一个demo\",\n      \"created_time\": \"1571296951000\",\n      \"updated_time\": \"1571296951000\",\n      \"project_type\": \"scrum\",\n      \"creator\": {\n        \"user_num_id\": 4097,\n        \"user_id\": \"c4bd39f0573a436589714bedbcca8536\",\n        \"user_name\": \"mobile_user\",\n        \"domain_id\": \"2489d8cbba804db8bcd35384685ff3ac\",\n        \"domain_name\": \"mobile_user\",\n        \"nick_name\": \"Tom.M.Riddle\"\n      }\n    }\n  ],\n  \"total\": 1\n}"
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
