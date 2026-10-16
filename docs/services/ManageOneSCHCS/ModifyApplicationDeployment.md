# ModifyApplicationDeployment

修改应用部署。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --id
    required    string    path    应用部署ID。
  --graph_content
    required    string    body    部署参数。
  --name
    required    string    body    应用部署名称，只能由英文字母、中文、数字、中划线、下划线、小数点、空格组成，且不能以空格开头结尾，长度范围为1~128个字符。
  --description
    optional    string    body    描述，不能包含“>”和“<”字符，长度范围为0~256个字符。
  --execute_time
    optional    string    body    执行时间，多个时间之间用逗号隔开，如“10:00,11:00”。
  --input_params.[N].is_sensitive
    optional    integer    body    是否敏感参数，0否1是。
  --input_params.[N].key
    optional    string    body    参数名称。
  --input_params.[N].value
    optional    string    body    参数值。
  --mode
    optional    string    body    执行方式。
  --output_params.[N].is_sensitive
    optional    integer    body    是否敏感参数，0否1是。
  --output_params.[N].key
    optional    string    body    参数名称。
  --output_params.[N].value
    optional    string    body    参数值。
  --specified_end_at
    optional    string    body    定时执行结束时间，格式：年-月-日，如“2020-07-31”。
  --specified_start_at
    optional    string    body    定时执行开始时间，格式：年-月-日，如“2020-07-20”。
  --time_zone
    optional    string    body    当前用户的时区。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyApplicationDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyApplicationDeployment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "execute_time": "value",
    "graph_content": "value",
    "input_params": [
      {
        "is_sensitive": 1,
        "key": "value",
        "value": "value"
      }
    ],
    "mode": "value",
    "name": "value",
    "output_params": [
      {
        "is_sensitive": 1,
        "key": "value",
        "value": "value"
      }
    ],
    "specified_end_at": "value",
    "specified_start_at": "value",
    "time_zone": "value"
  },
  "path": {
    "application_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
