# ShowJobEvent

获取作业事件

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/{{job_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    Locale语言类型，zh_cn返回中文，en_us返回英文
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --job_id
    required    string    path    作业id
```

## 请求示例

```bash
hcloud eiHealth ShowJobEvent/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    条数
  events.[N].action_name
    string    执行动作名称
  events.[N].count
    integer    作业启动事件发生次数
  events.[N].first_timestamp
    string    作业启动事件首次上报时间
  events.[N].last_timestamp
    string    作业启动事件末次上报时间
  events.[N].message
    string    作业启动事件详细信息
  events.[N].reason
    string    作业启动事件状态
  events.[N].type
    string    作业启动事件类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "events": [
    {
      "action_name": "create",
      "count": 1,
      "first_timestamp": "2021-01-30T02:34:36Z",
      "last_timestamp": "2021-01-30T02:34:36Z",
      "message": "创建k8s Job对象 app1-1-0-093a002fa000217 成功",
      "reason": "创建成功##SuccessfulCreate",
      "type": "Normal"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
