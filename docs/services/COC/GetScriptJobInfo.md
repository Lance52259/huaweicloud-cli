# GetScriptJobInfo

查询执行：基本信息
执行类型、执行名称、创建人、创建时间、结束时间、执行状态、标签（脚本id，脚本名，执行脚本参数，执行用户，超时时长、成功率阈值）

不同的任务类型消费标签中的不同key

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/script/orders/{{execute_uuid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --execute_uuid
    required    string    path    脚本工单的执行Id，取自executeJobScript和ListJobScriptOrders返回体中
```

## 请求示例

1. 执行 `hcloud COC GetScriptJobInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC GetScriptJobInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

```bash
hcloud COC GetScriptJobInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.execute_uuid
    string    执行uuid
  data.gmt_created
    integer    执行创建时间
  data.gmt_finished
    integer    执行完成时间
  data.execute_costs
    integer    执行耗时，单位：秒
  data.creator
    string    创建人
  data.status
    string    执行状态
  data.properties.script_uuid
    string    脚本uuid
  data.properties.script_name
    string    脚本名称
  data.properties.script_version_uuid
    integer    脚本版本uuid
  data.properties.script_version_name
    string    脚本版本名
  data.properties.current_execute_batch_index
    integer    当前执行批次index
  data.properties.execute_param.resourceful
    boolean    该参数已废弃，传入该参数不会生效。
  data.properties.execute_param.timeout
    integer    超时时间，单位：秒，取值范围待定，5 < timeout < 1800
  data.properties.execute_param.success_rate
    number    成功率，支持小数点后一位
  data.properties.execute_param.execute_user
    string    脚本执行用户，如：root
  data.properties.execute_param.script_params.[N].param_name
    string    脚本入参的名称,同一个脚本，参数名不能重复
  data.properties.execute_param.script_params.[N].param_value
    string    脚本入参的值，默认必填。有引用参数（param_refer不为空）时，允许为空
    1.参数长度为1-4096位
    2.可以包含大写字母、小写字母、数字及特殊字符(_-/.* ?:",=+@#\[{]})
    3.禁止出现连续'.'
  data.properties.execute_param.script_params.[N].param_order
    integer    该参数已废弃，传入该参数不会生效。
  data.properties.execute_param.script_params.[N].param_refer.refer_type
    string    参数引用类型：PARAM_STORE
  data.properties.execute_param.script_params.[N].param_refer.param_id
    string    引用参数的唯一主键id
  data.properties.execute_param.script_params.[N].param_refer.param_version
    string    引用参数的版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "creator": "xxxxxxxxxxxcontainer1",
    "execute_costs": 311282,
    "execute_uuid": "SCT2023102211473xxxxxxxxxx",
    "gmt_created": 1697946452186,
    "gmt_finished": 1697946763469,
    "properties": {
      "current_execute_batch_index": 1,
      "execute_param": {
        "execute_user": "root",
        "resourceful": true,
        "script_params": [],
        "success_rate": 100,
        "timeout": 300
      },
      "script_name": "xjptxxxxxxxx",
      "script_source": "CUSTOM_SCRIPT",
      "script_uuid": "SC2023101717xxxxxxxxxxxxx"
    },
    "status": "CANCELED"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
