# ShowDetailOfChannel

查询指定事件通道详情。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/channels/{{channel_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    path    指定查询的事件通道ID
  --enterprise_project_id
    optional    string    query    企业项目id
```

## 请求示例

```bash
hcloud EG ShowDetailOfChannel --cli-profile=profileName --project_id=value --channel_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    通道ID
  name
    string    通道名称
  description
    string    通道描述
  provider_type
    string    通道提供方类型，OFFICIAL：官方事件通道；CUSTOM：自定义事件通道；PARTNER：伙伴事件通道
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
  enterprise_project_id
    string    企业项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-12-09 09:00:00",
  "description": "first channel",
  "enterprise_project_id": "string",
  "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
  "name": "channel",
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
