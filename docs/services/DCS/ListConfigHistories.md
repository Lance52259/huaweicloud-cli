# ListConfigHistories

查询实例的参数修改记录列表，支持按照关键字查询

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/config-histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud DCS ListConfigHistories --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  history_num
    integer    实例参数修改记录个数
  histories.[N].history_id
    string    修改记录ID
  histories.[N].type
    string    修改类型
  histories.[N].created_at
    string    修改时间
  histories.[N].status
    string    修改状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "created_at": "2022-10-20T03:37:44.636Z",
      "history_id": "4ae8507f-7992-40e2-9928-41ccf1db4bdc",
      "status": "SUCCESS",
      "type": "config_param"
    }
  ],
  "history_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
