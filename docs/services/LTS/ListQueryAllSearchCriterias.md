# ListQueryAllSearchCriterias

查询日志组下所有快速查询

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/lts/groups/{{group_id}}/search-criterias`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    租户想查询的日志流所在的日志组的groupid，一般为36位字符串。
    
    缺省值：None
    
    最小长度：36
    
    最大长度：36
```

## 请求示例

```bash
hcloud LTS ListQueryAllSearchCriterias --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "search_criterias": [
    {
      "criterias": [],
      "log_stream_id": "c0e668bd-32eb-428d-8d9b-8ff9e17b054e",
      "log_stream_name": "lts-topic-lqd接口cs"
    },
    {
      "criterias": [],
      "log_stream_id": "e142ef8e-0702-4a6f-abb0-172e0eaf8f36",
      "log_stream_name": "lts-urltwo网址"
    },
    {
      "criterias": [],
      "log_stream_id": "99e2b128-1771-4678-83c0-0d14410ffcf1",
      "log_stream_name": "lts-lts01-委托接入"
    },
    {
      "criterias": [],
      "log_stream_id": "d2a3ed40-8dba-4538-9522-6e6455101787",
      "log_stream_name": "lts-split-定时sql测试"
    },
    {
      "criterias": [],
      "log_stream_id": "774cee72-fc25-4e2d-a2f2-d0379c8605a4",
      "log_stream_name": "lts-topic-lqdSQLtest"
    },
    {
      "criterias": [],
      "log_stream_id": "2413e15a-1fa9-47a6-ac50-8be75ca569e6",
      "log_stream_name": "lts-topic-lqd600"
    },
    {
      "criterias": [],
      "log_stream_id": "6595c251-18ef-4f97-a5c4-29877eaf8dc3",
      "log_stream_name": "lts-topic-JSON格式"
    },
    {
      "criterias": [],
      "log_stream_id": "eaeb0d3d-89bb-47e4-b6b6-e01bd41af2e0",
      "log_stream_name": "lts-TEST-A3"
    },
    {
      "criterias": [],
      "log_stream_id": "1bc454cd-e352-4939-a7a5-f515eee0af85",
      "log_stream_name": "lts-duo-numberone"
    },
    {
      "criterias": [],
      "log_stream_id": "2b899d46-218c-4f0c-8ace-a36a290a83a0",
      "log_stream_name": "lts-test64结构化"
    },
    {
      "criterias": [],
      "log_stream_id": "6b78cb81-9199-4463-8445-611dbd088e72",
      "log_stream_name": "lts-urlip端口"
    },
    {
      "criterias": [
        {
          "criteria": "content : this",
          "id": "6be3877c-66d0-4189-b05c-25704a3213b7",
          "name": "testCreate",
          "search_type": "ORIGINALLOG"
        }
      ],
      "log_stream_id": "f3d853be-0576-4dff-aee9-c093e4924b63",
      "log_stream_name": "lts-topic-lqdjiegou"
    },
    {
      "criterias": [],
      "log_stream_id": "60906859-e91e-4d4a-9a21-ae319f544567",
      "log_stream_name": "lts-lqd-Nginxshili"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0201",
    "details": "The log group does not existed"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
