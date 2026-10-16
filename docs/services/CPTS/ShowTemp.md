# ShowTemp

查询事务

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    事务id
```

## 请求示例

```bash
hcloud CPTS ShowTemp --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  temp_info.id
    integer    事务id
  temp_info.project_id
    integer    工程id
  temp_info.name
    string    事务名称
  temp_info.description
    string    事务描述
  temp_info.variables
    string    变量
  temp_info.contents.[N]
    array<object>    事务脚本信息
  temp_info.temp_type
    integer    事务类型（弃用）
  temp_info.for_loop_params.[N]
    array<object>    旧版本逻辑控制器字段，当前已未使用
  temp_info.logic_controller.for_loop_params
    string    旧版本逻辑控制器字段，当前已未使用
  temp_info.logic_controller.condition
    string    逻辑控制器条件
  temp_info.enable_pre
    boolean    是否启用预置事务，当前版本已未使用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "temp_info": {
    "contents": [
      {
        "conditions": null,
        "content": [
          {
            "content": {
              "body_type": 0,
              "bodys": [],
              "check_end_length": null,
              "check_end_str": null,
              "check_end_type": null,
              "connect_timeout": 5000,
              "connect_type": 1,
              "headers": [
                {
                  "key": "Content-Type",
                  "value": "application/json"
                }
              ],
              "http_version": "HTTP/1.1",
              "method": "GET",
              "name": "Msg-73387",
              "protocol_type": 2,
              "return_timeout": 5000,
              "return_timeout_param": null,
              "url": "https://www.domain-example.com"
            },
            "content_type": 2
          }
        ],
        "content_id": 21531,
        "data": null,
        "data_type": 0,
        "index": -1,
        "is_continue": false,
        "is_disabled": false,
        "selected_temp_name": ""
      }
    ],
    "description": "",
    "enable_pre": false,
    "for_loop_params": [],
    "id": 21531,
    "logic_controller": {
      "condition": null,
      "for_loop_params": null
    },
    "name": "transaction",
    "project_id": 17543,
    "temp_type": 0,
    "variables": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
