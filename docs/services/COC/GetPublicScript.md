# GetPublicScript

展示公共脚本详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/public-scripts/{{script_uuid}}`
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
  --script_uuid
    required    string    path    公共脚本Uuid
```

## 请求示例

1. 执行 `hcloud COC GetPublicScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC GetPublicScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "script_uuid": "value"
  }
}
```

```bash
hcloud COC GetPublicScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.script_uuid
    string    脚本uuid
  data.name
    string    脚本名称
  data.description
    string    脚本描述
  data.type
    string    脚本类型
    SHELL:shell脚本，
    PYTHON:Python脚本，
    BAT:Bat脚本，
  data.content
    string    脚本内容
  data.script_params.[N].param_name
    string    参数名仅支持字母、数字以及下划线
  data.script_params.[N].param_value
    string    1.参数长度为1-4096位
    2.可以包含大写字母、小写字母、数字及特殊字符(_-/.* ?:",=+@#\[{]})
    3.禁止出现连续'.'
  data.script_params.[N].param_description
    string    参数描述
  data.script_params.[N].param_order
    integer    该参数已废弃，传入该参数不会生效。
  data.script_params.[N].sensitive
    boolean    是否是敏感参数
  data.gmt_created
    integer    创建时间
  data.properties.risk_level
    string    风险等级
    LOW:低风险
    MEDIUM:中风险
    HIGH:高风险
  data.properties.version
    string    脚本版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "content": "echo \"${aaa}\"",
    "description": "测试echo",
    "gmt_created": 1686059454716,
    "name": "testEcho",
    "properties": {
      "risk_level": "LOW",
      "version": "v1.0.0"
    },
    "provider": "HWC.ECS",
    "script_params": [
      {
        "param_description": "测试参数",
        "param_name": "value",
        "param_order": 1,
        "param_value": "aaa",
        "sensitive": false
      }
    ],
    "script_uuid": "SC2023083111030804153ddb7",
    "type": "SHELL"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
