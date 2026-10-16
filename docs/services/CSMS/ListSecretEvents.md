# ListSecretEvents

查询当前用户在本项目下创建的所有事件。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/csms/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    每页返回的个数。
    
    默认值：50。
  --marker
    optional    string    query    分页查询起始的事件名称，为空时为查询第一页
```

## 请求示例

```bash
hcloud CSMS ListSecretEvents --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].name
    string    事件通知名称。
  events.[N].event_id
    string    事件通知的资源标识符。
  events.[N].event_types.[N]
    array<string>    本次事件通知的基础事件列表，基础事件类型如下。
    
    SECRET_VERSION_CREATED：版本创建
    SECRET_VERSION_EXPIRED：版本过期
    SECRET_ROTATED：凭据轮转
    SECRET_DELETED：凭据删除
    
    列表包含的基础事件类型不能重复。
  events.[N].state
    string    事件通知状态，取值如下。
    
    ENABLED：表示启用状态
    DISABLED：表示禁用状态
  events.[N].create_time
    integer    事件通知创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  events.[N].update_time
    integer    事件通知上次更新时间，时间戳，即从1970年1月1日至该时间的总秒数。
  events.[N].notification.target_type
    string    事件通知的对象类型。
  events.[N].notification.target_id
    string    事件通知的对象ID。
  events.[N].notification.target_name
    string    事件通知的对象名称。
  page_info.next_marker
    string    下一页查询地址（本页的末尾凭据名称，下一页起始凭据名称）。
  page_info.previous_marker
    string    本页的起始凭据名称，上一页末尾凭据名称。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "create_time": 1669042498000,
      "event_id": "120eeafd-eca5-4098-8733-c1b369f3a450",
      "event_types": [
        "SECRET_VERSION_CREATED",
        "SECRET_VERSION_EXPIRED",
        "SECRET_VERSION_NEAR_EXPIRY",
        "SECRET_DELETED"
      ],
      "name": "TestEvent1",
      "notification": {
        "target_id": "urn:smn:cn-north-4:dc3b7c85759141a991da17423c0f2068:smn-target-name",
        "target_name": "smn-target-name",
        "target_type": "SMN"
      },
      "state": "ENABLED",
      "update_time": 1669042498000
    },
    {
      "create_time": 1669041491000,
      "event_id": "1d251c99-37d2-4396-86ce-f000d3aa9850",
      "event_types": [
        "SECRET_VERSION_CREATED",
        "SECRET_VERSION_EXPIRED",
        "SECRET_VERSION_NEAR_EXPIRY",
        "SECRET_DELETED"
      ],
      "name": "TestEvent2",
      "notification": {
        "target_id": "urn:smn:cn-north-4:dc3b7c85759141a991da17423c0f2068:smn-target-name",
        "target_name": "smn-target-name",
        "target_type": "SMN"
      },
      "state": "ENABLED",
      "update_time": 1669041491000
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "TestEvent2",
    "previous_marker": "TestEvent3"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
