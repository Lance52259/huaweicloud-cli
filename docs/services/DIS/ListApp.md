# ListApp

本接口用于查询APP列表。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次请求返回APP列表的最大数量。
  --start_app_name
    optional    string    query    从该app名称开始返回app列表，返回的app列表不包括此app名称。
  --stream_name
    optional    string    query    返回该通道下的app列表。
```

## 请求示例

```bash
hcloud DIS ListApp --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  has_more_app
    boolean    是否还有更多满足条件的App。
    
    - true：是。
    - false：否。
  apps.[N].app_name
    string    App的名称。
  apps.[N].app_id
    string    App的唯一标识符。
  apps.[N].create_time
    integer    App创建的时间，单位毫秒。
  apps.[N].commit_checkpoint_stream_names.[N]
    array<string>    关联通道列表。
  total_number
    integer    满足条件的App总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_id": "bd6IPpvgiIflQPMpi9M",
      "app_name": "newstream",
      "create_time": 1593569685875
    }
  ],
  "has_more_app": true,
  "total_number": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
