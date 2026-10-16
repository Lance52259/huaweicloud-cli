# GetDocumentAtomicInfo

获取原子能力详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/atomics/{{atomic_unique_key}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --atomic_unique_key
    required    string    path    -
```

## 请求示例

```bash
hcloud COC GetDocumentAtomicInfo --cli-profile=profileName --atomic_unique_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.atomic_unique_key
    string    原子能力唯一标识：只允许字母+下划线，字母开头
  data.atomic_name_zh
    string    中文名
  data.atomic_name_en
    string    英文名
  data.tags.[N]
    array<string>    标签信息
  data.inputs.[N].param_key
    string    参数变量名，执行时原子能力内引用
  data.inputs.[N].param_name_zh
    string    参数中文名，下拉展示时使用
  data.inputs.[N].param_name_en
    string    参数英文名，下拉展示时使用
  data.inputs.[N].required
    boolean    是否必填
  data.inputs.[N].param_type
    string    参数类型：常量/字典
  data.inputs.[N].min
    integer    最小值
  data.inputs.[N].max
    integer    最大值
  data.inputs.[N].min_len
    integer    长度最小值
  data.inputs.[N].max_len
    integer    长度最大值
  data.inputs.[N].pattern
    string    正则限制表达式
  data.outputs.supported
    boolean    -
  data.outputs.type
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "atomic_name_en": "Execute script",
    "atomic_name_zh": "自定义脚本执行",
    "atomic_unique_key": "custom_script_execute",
    "display_region": "REQUIRED",
    "inputs": [
      {
        "default_value": "0",
        "max": 1200,
        "max_len": null,
        "min": 0,
        "min_len": null,
        "param_enums": null,
        "param_key": "wait_uniagent_time",
        "param_name_en": "Maximum Waiting Time for UniAgent Startup (second)",
        "param_name_zh": "最大等待Uniagent启动时间（秒）",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": false,
        "type": "integer"
      },
      {
        "default_value": null,
        "max": null,
        "max_len": null,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "script_uuid",
        "param_name_en": "Script uuid",
        "param_name_zh": "脚本uuid",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": null
      },
      {
        "default_value": null,
        "max": null,
        "max_len": 32,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "execute_user",
        "param_name_en": "Script execute os user",
        "param_name_zh": "脚本执行用户",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": "string"
      },
      {
        "default_value": "60",
        "max": 1800,
        "max_len": null,
        "min": 6,
        "min_len": null,
        "param_enums": null,
        "param_key": "timeout",
        "param_name_en": "Script execute timeout (second)",
        "param_name_zh": "脚本执行超时时长（秒）",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": "integer"
      },
      {
        "default_value": "100",
        "max": 100,
        "max_len": null,
        "min": 0,
        "min_len": null,
        "param_enums": null,
        "param_key": "success_rate",
        "param_name_en": "Success rate (%)",
        "param_name_zh": "成功率阈值（%）",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": false,
        "type": "integer"
      },
      {
        "default_value": null,
        "max": null,
        "max_len": null,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "script_params",
        "param_name_en": "Script execute inputs",
        "param_name_zh": "脚本入参",
        "param_type": "DICTIONARY",
        "pattern": null,
        "required": false,
        "type": null
      }
    ],
    "outputs": {
      "supported": false,
      "type": null
    },
    "tags": [
      "CUSTOM"
    ],
    "target_instance": {
      "limit": null,
      "required": true
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
